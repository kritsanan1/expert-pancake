package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "strconv"
    "time"

    "github.com/example/vehiclerbac/internal/auth"
    "github.com/example/vehiclerbac/internal/config"
    "github.com/example/vehiclerbac/internal/middleware"
    "github.com/example/vehiclerbac/internal/models"
    "github.com/go-chi/chi/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "golang.org/x/crypto/bcrypt"
)

type API struct {
    cfg  config.Config
    pool *pgxpool.Pool
}

func NewAPI(cfg config.Config, pool *pgxpool.Pool) *API {
    return &API{cfg: cfg, pool: pool}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
    writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type registerRequest struct {
    Email     string       `json:"email"`
    Password  string       `json:"password"`
    Role      models.Role  `json:"role"`
    CompanyID *int64       `json:"company_id"`
}

func (a *API) Register(w http.ResponseWriter, r *http.Request) {
    var req registerRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid payload", http.StatusBadRequest)
        return
    }
    if req.Email == "" || req.Password == "" || req.Role == "" {
        http.Error(w, "missing fields", http.StatusBadRequest)
        return
    }
    hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    var id int64
    err := a.pool.QueryRow(context.Background(), `
        INSERT INTO users (email, password_hash, role, company_id)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `, req.Email, string(hash), req.Role, req.CompanyID).Scan(&id)
    if err != nil {
        http.Error(w, "could not create user", http.StatusConflict)
        return
    }
    writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

type loginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
    var req loginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid payload", http.StatusBadRequest)
        return
    }
    var id int64
    var passwordHash string
    var role string
    var companyID *int64
    err := a.pool.QueryRow(context.Background(), `
        SELECT id, password_hash, role, company_id FROM users WHERE email=$1
    `, req.Email).Scan(&id, &passwordHash, &role, &companyID)
    if err != nil {
        http.Error(w, "invalid credentials", http.StatusUnauthorized)
        return
    }
    if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil {
        http.Error(w, "invalid credentials", http.StatusUnauthorized)
        return
    }
    token, err := auth.GenerateJWT(a.cfg.JWTSecret, id, role, companyID, 24*time.Hour)
    if err != nil {
        http.Error(w, "failed to issue token", http.StatusInternalServerError)
        return
    }
    writeJSON(w, http.StatusOK, map[string]string{"access_token": token})
}

func (a *API) Me(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(middleware.CtxUserID).(int64)
    role := r.Context().Value(middleware.CtxUserRole).(string)
    var email string
    _ = a.pool.QueryRow(context.Background(), `SELECT email FROM users WHERE id=$1`, userID).Scan(&email)
    writeJSON(w, http.StatusOK, map[string]any{"id": userID, "email": email, "role": role})
}

// Vehicles
type vehicleRequest struct {
    Plate string `json:"plate"`
    Make  string `json:"make"`
    Model string `json:"model"`
    Year  int    `json:"year"`
    // Optional association fields are derived from auth context based on role
}

func (a *API) ListVehicles(w http.ResponseWriter, r *http.Request) {
    role := r.Context().Value(middleware.CtxUserRole).(string)
    userID := r.Context().Value(middleware.CtxUserID).(int64)
    var rows any
    switch role {
    case string(models.RoleAdmin):
        rows, _ = a.pool.Query(context.Background(), `SELECT id, owner_user_id, company_id, plate, make, model, year, created_at FROM vehicles ORDER BY created_at DESC`)
    case string(models.RoleCompany):
        cid, _ := r.Context().Value(middleware.CtxCompanyID).(int64)
        rows, _ = a.pool.Query(context.Background(), `SELECT id, owner_user_id, company_id, plate, make, model, year, created_at FROM vehicles WHERE company_id=$1 ORDER BY created_at DESC`, cid)
    default: // user
        rows, _ = a.pool.Query(context.Background(), `SELECT id, owner_user_id, company_id, plate, make, model, year, created_at FROM vehicles WHERE owner_user_id=$1 ORDER BY created_at DESC`, userID)
    }
    defer func() { if r, ok := rows.(interface{ Close() }); ok { r.Close() } }()
    type row struct{
        ID int64
        OwnerUserID *int64
        CompanyID *int64
        Plate, Make, Model string
        Year int
        CreatedAt time.Time
    }
    var result []models.Vehicle
    if rowsIter, ok := rows.(interface{ Next() bool; Scan(...interface{}) error }); ok {
        for rowsIter.Next() {
            var rr row
            _ = rowsIter.Scan(&rr.ID, &rr.OwnerUserID, &rr.CompanyID, &rr.Plate, &rr.Make, &rr.Model, &rr.Year, &rr.CreatedAt)
            result = append(result, models.Vehicle{ID: rr.ID, OwnerUserID: rr.OwnerUserID, CompanyID: rr.CompanyID, Plate: rr.Plate, Make: rr.Make, Model: rr.Model, Year: rr.Year, CreatedAt: rr.CreatedAt})
        }
    }
    writeJSON(w, http.StatusOK, result)
}

func (a *API) CreateVehicle(w http.ResponseWriter, r *http.Request) {
    role := r.Context().Value(middleware.CtxUserRole).(string)
    userID := r.Context().Value(middleware.CtxUserID).(int64)
    var req vehicleRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid payload", http.StatusBadRequest)
        return
    }
    var id int64
    switch role {
    case string(models.RoleAdmin):
        // Admin can create company-owned or user-owned; default to user-owned to self unless specified. For MVP, create as admin-owned with no owner.
        err := a.pool.QueryRow(context.Background(), `INSERT INTO vehicles (plate, make, model, year) VALUES ($1,$2,$3,$4) RETURNING id`, req.Plate, req.Make, req.Model, req.Year).Scan(&id)
        if err != nil { http.Error(w, "create failed", http.StatusInternalServerError); return }
    case string(models.RoleCompany):
        cid, _ := r.Context().Value(middleware.CtxCompanyID).(int64)
        err := a.pool.QueryRow(context.Background(), `INSERT INTO vehicles (company_id, plate, make, model, year) VALUES ($1,$2,$3,$4,$5) RETURNING id`, cid, req.Plate, req.Make, req.Model, req.Year).Scan(&id)
        if err != nil { http.Error(w, "create failed", http.StatusInternalServerError); return }
    default: // user
        err := a.pool.QueryRow(context.Background(), `INSERT INTO vehicles (owner_user_id, plate, make, model, year) VALUES ($1,$2,$3,$4,$5) RETURNING id`, userID, req.Plate, req.Make, req.Model, req.Year).Scan(&id)
        if err != nil { http.Error(w, "create failed", http.StatusInternalServerError); return }
    }
    writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *API) GetVehicle(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    role := r.Context().Value(middleware.CtxUserRole).(string)
    userID := r.Context().Value(middleware.CtxUserID).(int64)
    var v models.Vehicle
    var err error
    switch role {
    case string(models.RoleAdmin):
        err = a.pool.QueryRow(context.Background(), `SELECT id, owner_user_id, company_id, plate, make, model, year, created_at FROM vehicles WHERE id=$1`, id).Scan(&v.ID,&v.OwnerUserID,&v.CompanyID,&v.Plate,&v.Make,&v.Model,&v.Year,&v.CreatedAt)
    case string(models.RoleCompany):
        cid, _ := r.Context().Value(middleware.CtxCompanyID).(int64)
        err = a.pool.QueryRow(context.Background(), `SELECT id, owner_user_id, company_id, plate, make, model, year, created_at FROM vehicles WHERE id=$1 AND company_id=$2`, id, cid).Scan(&v.ID,&v.OwnerUserID,&v.CompanyID,&v.Plate,&v.Make,&v.Model,&v.Year,&v.CreatedAt)
    default:
        err = a.pool.QueryRow(context.Background(), `SELECT id, owner_user_id, company_id, plate, make, model, year, created_at FROM vehicles WHERE id=$1 AND owner_user_id=$2`, id, userID).Scan(&v.ID,&v.OwnerUserID,&v.CompanyID,&v.Plate,&v.Make,&v.Model,&v.Year,&v.CreatedAt)
    }
    if err != nil { http.Error(w, "not found", http.StatusNotFound); return }
    writeJSON(w, http.StatusOK, v)
}

func (a *API) UpdateVehicle(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    role := r.Context().Value(middleware.CtxUserRole).(string)
    userID := r.Context().Value(middleware.CtxUserID).(int64)
    var req vehicleRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "invalid payload", http.StatusBadRequest); return }
    var cmd string
    var args []interface{}
    switch role {
    case string(models.RoleAdmin):
        cmd = `UPDATE vehicles SET plate=$1, make=$2, model=$3, year=$4 WHERE id=$5`
        args = []interface{}{req.Plate, req.Make, req.Model, req.Year, id}
    case string(models.RoleCompany):
        cid, _ := r.Context().Value(middleware.CtxCompanyID).(int64)
        cmd = `UPDATE vehicles SET plate=$1, make=$2, model=$3, year=$4 WHERE id=$5 AND company_id=$6`
        args = []interface{}{req.Plate, req.Make, req.Model, req.Year, id, cid}
    default:
        cmd = `UPDATE vehicles SET plate=$1, make=$2, model=$3, year=$4 WHERE id=$5 AND owner_user_id=$6`
        args = []interface{}{req.Plate, req.Make, req.Model, req.Year, id, userID}
    }
    tag, err := a.pool.Exec(context.Background(), cmd, args...)
    if err != nil || tag.RowsAffected() == 0 { http.Error(w, "not found", http.StatusNotFound); return }
    writeJSON(w, http.StatusOK, map[string]string{"status":"updated"})
}

func (a *API) DeleteVehicle(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
    role := r.Context().Value(middleware.CtxUserRole).(string)
    userID := r.Context().Value(middleware.CtxUserID).(int64)
    var cmd string
    var args []interface{}
    switch role {
    case string(models.RoleAdmin):
        cmd = `DELETE FROM vehicles WHERE id=$1`
        args = []interface{}{id}
    case string(models.RoleCompany):
        cid, _ := r.Context().Value(middleware.CtxCompanyID).(int64)
        cmd = `DELETE FROM vehicles WHERE id=$1 AND company_id=$2`
        args = []interface{}{id, cid}
    default:
        cmd = `DELETE FROM vehicles WHERE id=$1 AND owner_user_id=$2`
        args = []interface{}{id, userID}
    }
    tag, err := a.pool.Exec(context.Background(), cmd, args...)
    if err != nil || tag.RowsAffected() == 0 { http.Error(w, "not found", http.StatusNotFound); return }
    w.WriteHeader(http.StatusNoContent)
}

