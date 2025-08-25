This document outlines the system architecture and key interaction flows for a multi-platform social media posting and management application, leveraging AI for content generation and robust payment/backend services.

---

## 1. Document Header

*   **Version**: 1.0
*   **Date**: August 24, 2025

---

## 2. System Overview

This system provides a robust platform for users to generate AI-powered social media content, schedule posts across multiple platforms, and manage their subscriptions. At its core, n8n acts as the central orchestration engine, connecting all external services with the Supabase backend.

**Key Components and Interactions:**

*   **Frontend (User Interface)**: The web or mobile application where users interact with the system. It communicates primarily with n8n (via API endpoints) and Supabase for real-time data and authentication.
*   **Supabase**:
    *   **PostgreSQL Database**: Stores all application data (users, posts, schedules, subscriptions, generated content).
    *   **Authentication (Auth)**: Manages user registration and login, including Google OAuth integration.
    *   **Realtime**: Enables instant updates for the frontend (e.g., post status changes, notifications).
    *   **Row Level Security (RLS)**: Enforces data access control directly at the database level.
*   **Google OAuth**: Provides secure, delegated user authentication, managed by Supabase Auth.
*   **n8n (Workflow Automation)**:
    *   **Orchestration Engine**: Connects all external APIs (Google Gemini, Ayrshare, Stripe) with Supabase.
    *   **API Gateway**: Exposes custom API endpoints/webhooks for frontend interaction.
    *   **Task Scheduler**: Manages scheduled post publishing.
    *   **Webhook Handler**: Processes events from Stripe and other services.
*   **Google Gemini**: AI service for generating and optimizing social media content based on user prompts. Called exclusively by n8n.
*   **Ayrshare APIs**: Multi-platform social media posting service. Called by n8n to publish content to various social networks.
*   **Stripe**: Payment gateway for handling subscriptions, recurring billing, and one-time payments. Initiated by n8n, and communicates status back to n8n via webhooks.

```mermaid
graph TD
    subgraph User Interaction
        A[Frontend UI]
    end

    subgraph Backend Services
        B[Supabase (DB, Auth, Realtime)]
        C[n8n (Workflow Orchestration)]
    end

    subgraph External APIs
        D[Google OAuth]
        E[Google Gemini (AI Content)]
        F[Ayrshare APIs (Social Posting)]
        G[Stripe (Payments)]
    end

    A -- User Actions --> B
    A -- API Calls --> C

    C -- Orchestrates API Calls --> E
    C -- Orchestrates API Calls --> F
    C -- Orchestrates API Calls --> G
    C -- Reads/Writes Data --> B

    B -- Handles Auth --> D
    G -- Webhooks --> C

    D -- Auth Tokens --> B
    E -- AI Content --> C
    F -- Post Status --> C
    G -- Payment Status --> C
```

---

## 3. User Workflows

### 3.1. User Registration & Login (Google OAuth)

This workflow describes how a user registers and logs in using their Google account.

```mermaid
graph TD
    A[User] --> B{Frontend UI};
    B -- "Click 'Sign in with Google'" --> C[Supabase Auth (via Frontend Client)];
    C -- "Redirect to Google for Consent" --> D[Google OAuth];
    D -- "Auth Code/Token" --> C;
    C -- "Verify Token, Create/Login User, Generate JWT" --> E[Supabase DB];
    E -- "Store User Data" --> E;
    C -- "Return JWT (Session)" --> B;
    B -- "Store Session, Logged In" --> A;
```

**Steps:**

1.  **User Initiates Login**: The user clicks "Sign in with Google" on the Frontend UI.
2.  **Frontend Delegates to Supabase Auth**: The Frontend client library calls Supabase Auth's `signInWithOAuth` method, providing Google as the provider.
3.  **Supabase Redirects to Google**: Supabase Auth generates an OAuth URL and redirects the user's browser to Google's authentication page.
4.  **Google Authentication**: The user logs into their Google account and grants the requested permissions.
5.  **Google Returns Authorization**: Google redirects the user back to the Supabase-configured callback URL, providing an authorization code or token.
6.  **Supabase Processes Authentication**: Supabase Auth receives the token, verifies it with Google, and either creates a new user account or logs in an existing one. It then generates a Supabase JSON Web Token (JWT).
7.  **Supabase Returns Session**: Supabase redirects the user back to the Frontend UI, including the JWT in the URL fragment or local storage.
8.  **Frontend Stores Session**: The Frontend extracts and stores the JWT securely (e.g., in local storage or cookies). The user is now authenticated and logged in.

### 3.2. AI Content Generation & Social Media Scheduling

This workflow details how a user generates content using AI and schedules it for posting.

```mermaid
graph TD
    A[User] --> B[Frontend UI];
    B -- "1. Input Prompt, Click 'Generate'" --> C[n8n API Endpoint];
    C -- "2. Call Gemini API with Prompt" --> D[Google Gemini];
    D -- "3. Generated Content" --> C;
    C -- "4. Save Draft to DB" --> E[Supabase DB];
    E -- "5. Draft Content ID" --> C;
    C -- "6. Return Generated Content" --> B;
    B -- "7. Review/Edit, Select Platforms, Set Schedule" --> F[Frontend UI];
    F -- "8. Click 'Schedule Post'" --> G[n8n API Endpoint];
    G -- "9. Save Scheduled Post to DB" --> H[Supabase DB];
    H -- "10. Scheduled Post ID" --> G;
    G -- "11. Set Internal Timer/Cron Job" --> I(n8n Scheduler);
    I -- "12. At Scheduled Time, Retrieve Post" --> J[Supabase DB];
    J -- "13. Post Details" --> I;
    I -- "14. Call Ayrshare API to Publish" --> K[Ayrshare APIs];
    K -- "15. Publishing Status" --> I;
    I -- "16. Update Post Status in DB" --> J;
    J -- "17. Realtime Update" --> F;
```

**Steps:**

1.  **User Initiates Generation**: User inputs a prompt on the Frontend and clicks "Generate Content".
2.  **Frontend Calls n8n**: The Frontend sends the prompt to a dedicated n8n API endpoint (e.g., `/api/generate-content`). The user's Supabase JWT is included for authorization.
3.  **n8n Calls Google Gemini**: n8n receives the request, extracts the prompt, and calls the Google Gemini API to generate content.
4.  **Gemini Returns Content**: Gemini processes the prompt and returns the AI-generated text to n8n.
5.  **n8n Saves Draft**: n8n saves the generated content as a draft post in the Supabase database (`draft_posts` table), associating it with the authenticated user ID.
6.  **n8n Returns Content to Frontend**: n8n returns the generated content and the draft post ID to the Frontend.
7.  **User Reviews & Schedules**: The user reviews, edits, and selects target social media platforms and a desired schedule time on the Frontend.
8.  **Frontend Submits for Scheduling**: User clicks "Schedule Post". The Frontend sends the final content, selected platforms, and schedule time to another n8n API endpoint (e.g., `/api/schedule-post`).
9.  **n8n Saves Scheduled Post**: n8n saves the complete post details into the `scheduled_posts` table in Supabase.
10. **n8n Sets Scheduler**: n8n sets an internal timer or a cron job based on the scheduled time.
11. **Scheduled Publishing (n8n)**: At the designated time, the n8n scheduler triggers a workflow.
12. **n8n Retrieves Post**: This workflow retrieves the full post details from the Supabase `scheduled_posts` table.
13. **n8n Calls Ayrshare**: n8n then calls the Ayrshare API to publish the content to the selected social media platforms.
14. **Ayrshare Publishes & Returns Status**: Ayrshare handles the actual posting and returns a status (success/failure, post IDs) to n8n.
15. **n8n Updates Post Status**: n8n updates the `scheduled_posts` table with the publishing status and any relevant information (e.g., direct links to published posts).
16. **Realtime Updates**: Supabase Realtime notifies the Frontend about the status change, updating the user's dashboard.

### 3.3. Subscription Checkout

This workflow outlines how a user subscribes to a paid plan.

```mermaid
graph TD
    A[User] --> B[Frontend UI];
    B -- "1. Select Plan" --> C[n8n API Endpoint (Create Checkout)];
    C -- "2. Create Stripe Checkout Session" --> D[Stripe];
    D -- "3. Checkout Session URL" --> C;
    C -- "4. Return Checkout Session URL" --> B;
    B -- "5. Redirect to Stripe Checkout" --> D;
    D -- "6. User Completes Payment" --> E(Stripe Webhook);
    E -- "7. 'checkout.session.completed' Webhook" --> F[n8n Webhook Endpoint];
    F -- "8. Verify Webhook, Update Subscription in DB" --> G[Supabase DB];
    G -- "9. Subscription Status Update" --> F;
    F -- "10. (Optional) Trigger Welcome Email/Provision Features" --> H(External Email Service);
    G -- "11. Realtime Update" --> B;
```

**Steps:**

1.  **User Selects Plan**: The user selects a subscription plan on the Frontend UI.
2.  **Frontend Calls n8n**: The Frontend sends the selected plan ID (and user ID from JWT) to a dedicated n8n API endpoint (e.g., `/api/create-checkout-session`).
3.  **n8n Creates Stripe Checkout Session**: n8n uses the Stripe API to create a new Checkout Session, specifying the product/price, customer (if known), and success/cancel URLs (pointing back to the Frontend). It also configures a Stripe webhook endpoint (pointing to n8n) for payment status updates.
4.  **Stripe Returns Session URL**: Stripe returns a unique Checkout Session URL to n8n.
5.  **n8n Returns URL to Frontend**: n8n passes this URL back to the Frontend.
6.  **Frontend Redirects User**: The Frontend redirects the user's browser to the Stripe Checkout page.
7.  **User Completes Payment**: The user provides payment details and completes the subscription on Stripe's secure page.
8.  **Stripe Sends Webhook**: Upon successful payment (or other relevant events), Stripe sends a `checkout.session.completed` (or similar) webhook event to the n8n webhook endpoint configured earlier.
9.  **n8n Processes Webhook**: n8n receives the webhook, verifies its authenticity (using Stripe's signature), and extracts payment/subscription details.
10. **n8n Updates Supabase**: n8n updates the user's subscription status in the Supabase database (`subscriptions` table), including plan ID, start date, and expiry.
11. **(Optional) Post-Payment Actions**: n8n can trigger additional actions, such as sending a welcome email, provisioning features, or updating user roles.
12. **Realtime Updates**: Supabase Realtime notifies the Frontend about the subscription status change, updating the user's UI.

---

## 4. Data Flows

### 4.1. User Profile and Authentication Data Flow

This outlines how user information and authentication state are managed.

```mermaid
graph LR
    subgraph Frontend
        A[User Session (JWT)]
        B[User Profile Display]
    end

    subgraph Supabase
        C[Supabase Auth (Users Table)]
        D[Public.Profiles Table]
        E[Row Level Security (RLS)]
        F[Realtime]
    end

    subgraph n8n
        G[Authenticated API Calls]
    end

    subgraph Google OAuth
        H[Google User Data]
    end

    H -- 1. Provides Identity --> C
    C -- 2. Stores User & Issues JWT --> A
    A -- 3. Sent with Requests --> G
    A -- 4. Read by Frontend --> B
    G -- 5. Verifies JWT, Accesses DB --> C
    G -- 6. Reads/Writes User Profile --> D
    D -- 7. Enforced by --> E
    D -- 8. Changes trigger --> F
    F -- 9. Updates --> B
```

**Description:**

1.  **Google OAuth Provides Identity**: When a user logs in via Google OAuth, Google provides their basic identity information (email, name, Google ID) to Supabase Auth.
2.  **Supabase Stores User & Issues JWT**: Supabase Auth creates or updates the user record in its `auth.users` table and issues a JSON Web Token (JWT) representing the authenticated session. This JWT is sent to the Frontend.
3.  **User Session (JWT) in Frontend**: The Frontend stores this JWT securely and includes it in all subsequent authenticated API calls to Supabase and n8n.
4.  **Frontend Reads Profile Data**: The Frontend uses the JWT to fetch and display the user's profile information.
5.  **n8n Authenticated API Calls**: When the Frontend calls an n8n endpoint for actions requiring user context, the JWT is included. n8n is configured to verify this JWT (either by calling a Supabase introspection endpoint or validating the signature locally if the public key is exposed).
6.  **n8n Reads/Writes Profile**: After successful JWT verification, n8n can safely interact with the `public.profiles` table (a custom table linked to `auth.users`) to read or update user-specific data beyond what's in `auth.users`.
7.  **RLS Enforcement**: Supabase's Row Level Security (RLS) policies are applied to `public.profiles` and other data tables, ensuring that users (and n8n acting on their behalf) can only access or modify data they own or are authorized for.
8.  **Realtime Updates**: Any changes to user profile data (e.g., `public.profiles` table) can trigger Supabase Realtime events.
9.  **Frontend Profile Updates**: The Frontend, subscribed to these Realtime channels, receives updates and dynamically refreshes the user's displayed profile.

### 4.2. Content and Scheduling Data Flow

This outlines the lifecycle of social media content from generation to publication.

```mermaid
graph TD
    subgraph User Input
        A[User Prompt (Frontend)]
    end

    subgraph AI Generation
        B[Google Gemini]
    end

    subgraph Orchestration
        C[n8n Workflow]
    end

    subgraph Data Storage
        D[Supabase DB: draft_posts]
        E[Supabase DB: scheduled_posts]
        F[Supabase DB: published_posts]
    end

    subgraph Social Media Publishing
        G[Ayrshare APIs]
        H[Social Media Platforms]
    end

    A -- 1. Sent to --> C
    C -- 2. Query with --> B
    B -- 3. Generated Content --> C
    C -- 4. Save to --> D
    D -- 5. Review/Edit by User --> A
    A -- 6. Schedule Post Request --> C
    C -- 7. Save to --> E
    C -- 8. Scheduled Trigger --> C
    C -- 9. Retrieve from --> E
    C -- 10. Publish via --> G
    G -- 11. Posts to --> H
    H -- 12. Post Status/Links --> G
    G -- 13. Update Status --> C
    C -- 14. Update/Move to --> E
    C -- 15. Create Record in --> F
```

**Description:**

1.  **User Prompt**: A user enters a prompt in the Frontend, which is sent to n8n.
2.  **Gemini Query**: n8n sends the prompt to Google Gemini for AI-powered content generation.
3.  **Generated Content**: Gemini returns the generated text/media to n8n.
4.  **Save Draft**: n8n saves this content as a draft in the `draft_posts` table in Supabase.
5.  **User Review/Edit**: The Frontend displays the draft, allowing the user to review and edit it.
6.  **Schedule Post Request**: Once satisfied, the user submits the finalized content, target platforms, and schedule time to n8n.
7.  **Save Scheduled Post**: n8n saves these details into the `scheduled_posts` table in Supabase.
8.  **Scheduled Trigger**: At the designated time, an n8n internal scheduler or cron job triggers the publishing workflow.
9.  **Retrieve Post**: The n8n workflow retrieves the specific post details from `scheduled_posts`.
10. **Publish via Ayrshare**: n8n calls the Ayrshare API to publish the content to the selected social media platforms.
11. **Posts to Social Media**: Ayrshare successfully publishes the content.
12. **Post Status/Links**: Ayrshare returns status information (e.g., success, error, direct links to published posts) to n8n.
13. **Update Status**: n8n receives this status.
14. **Update `scheduled_posts`**: n8n updates the `scheduled_posts` entry with the final status and links.
15. **Create `published_posts` Record**: Optionally, n8n can move or copy the successfully published post details to a `published_posts` table for historical tracking and analytics.

---

## 5. Error Handling

Effective error handling is crucial for system reliability and user experience.

*   **API/Service Level (General)**:
    *   **Retry Mechanisms**: For transient network errors or service unavailability (e.g., Gemini, Ayrshare, Stripe), n8n workflows will implement exponential backoff and retry logic.
    *   **Circuit Breakers**: To prevent cascading failures, services (or n8n interacting with them) can implement circuit breakers that temporarily stop requests to failing external services.
    *   **Idempotency**: Critical operations (e.g., payment processing via Stripe, scheduling posts) should be idempotent to prevent duplicate actions if retries occur. Stripe APIs are largely idempotent.
    *   **Fallback Logic**: Where possible, implement fallback mechanisms (e.g., provide a generic message if AI content generation fails, but this should be rare).
*   **n8n Workflow Level**:
    *   **Dedicated Error Branches**: n8n workflows will have explicit error handling nodes that catch exceptions (e.g., failed HTTP requests, data validation errors).
    *   **Notifications**: Critical failures (e.g., payment webhooks failing, post scheduling errors) will trigger alerts (e.g., Slack, email) to the operations team.
    *   **Logging**: All errors and relevant context will be logged within n8n's execution history and/or pushed to a centralized logging service.
    *   **Dead-Letter Queues (DLQ)**: For asynchronous processes (e.g., webhooks), failed messages can be sent to a DLQ for manual review and reprocessing, preventing data loss.
*   **Supabase Level**:
    *   **Database Transactions**: For multi-step data modifications, use database transactions to ensure atomicity. If any step fails, the entire transaction is rolled back.
    *   **Constraints and Validation**: Utilize database constraints (NOT NULL, UNIQUE, foreign keys) and Supabase's built-in validation to maintain data integrity.
    *   **Error Logging**: Supabase's database logs will capture critical errors, which can be monitored.
*   **Frontend UI Level**:
    *   **Informative Error Messages**: Display user-friendly, actionable error messages instead of technical jargon.
    *   **Graceful Degradation**: If an optional feature fails (e.g., AI content generation), the core functionality (manual posting) should still be available.
    *   **User Feedback**: Provide visual cues for loading states, success messages, and error notifications to keep users informed.
    *   **Retry Options**: Offer users the ability to retry actions that failed due to transient issues.

---

## 6. Security Flows

Security is paramount, covering authentication, authorization, and data protection.

### 6.1. User Authentication & Session Management

*   **Primary Authentication**: Users authenticate via **Google OAuth**, which is orchestrated and managed by **Supabase Auth**.
*   **Supabase JWTs**: Upon successful Google OAuth, Supabase Auth issues a JSON Web Token (JWT). This JWT contains claims about the user (e.g., user ID, roles) and is cryptographically signed by Supabase.
*   **Frontend Storage**: The Frontend stores the JWT securely (e.g., in `localStorage` or HttpOnly cookies) and sends it with every authenticated request to Supabase and n8n.
*   **JWT Expiration & Refresh**: JWTs have a short expiry. Supabase Auth handles token refreshing automatically, providing a seamless user experience while maintaining security.

### 6.2. API Authorization

*   **Frontend to Supabase (via PostgREST)**:
    *   **JWT Verification**: Supabase's PostgREST API gateway automatically verifies the JWT for every request.
    *   **Row-Level Security (RLS)**: Crucially, **Supabase RLS policies** are applied to all sensitive tables (e.g., `draft_posts`, `scheduled_posts`, `subscriptions`). These policies use the user ID from the JWT (`auth.uid()`) to ensure users can only access or modify their own data.
    *   **Public/Private Access**: Some tables or functions might be publicly accessible (e.g., landing page content), while most require authentication and specific RLS policies.
*   **Frontend to n8n**:
    *   **JWT Forwarding**: The Frontend forwards the Supabase JWT with requests to n8n API endpoints.
    *   **n8n JWT Verification**: The n8n workflows receiving these requests must verify the JWT. This can be done by:
        *   Sending the JWT to Supabase's introspection endpoint (e.g., `/auth/v1/user`) to validate and retrieve user details.
        *   If the Supabase public key is exposed, n8n can cryptographically verify the JWT's signature locally.
    *   **Role-Based Access**: After verification, n8n can use user roles (from JWT claims or Supabase profile data) to authorize specific actions within the workflow (e.g., only "admin" users can perform certain operations).
*   **n8n to External Services (Gemini, Ayrshare, Stripe)**:
    *   **Secrets Management**: API keys, secrets, and credentials for Gemini, Ayrshare, and Stripe are stored securely within **n8n's Credentials Manager**. These are encrypted at rest and injected into workflows at runtime.
    *   **Least Privilege**: n8n connections to external services should be configured with the minimum necessary permissions.

### 6.3. Data Security & Integrity

*   **Encryption In Transit**: All communication between Frontend, Supabase, n8n, and external services uses **HTTPS/TLS** for encryption.
*   **Encryption At Rest**: Supabase (PostgreSQL) encrypts data at rest. n8n credentials are also encrypted at rest.
*   **Supabase RLS**: As mentioned, RLS is the primary mechanism for fine-grained access control within the database, preventing unauthorized data access or modification.
*   **Input Validation**: All data inputs (from Frontend, webhooks) are rigorously validated by n8n and Supabase to prevent injections (SQL, XSS) and ensure data integrity.
*   **Webhook Security**:
    *   **Stripe Webhooks**: n8n verifies the authenticity of Stripe webhooks by checking the **Stripe-Signature header**. This prevents spoofed webhook events from triggering actions.
    *   **n8n Webhook Endpoints**: Custom n8n webhook endpoints can be secured with unique, unguessable URLs and/or custom API keys/tokens in request headers for additional protection.
*   **Regular Audits and Updates**: The entire system, including dependencies and libraries, will undergo regular security audits and stay updated to patch vulnerabilities.
