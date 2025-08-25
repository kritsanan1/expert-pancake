This document outlines a practical backend implementation plan for a social media management application, leveraging the specified technical stack.

---

# Backend Implementation Guide

**Version**: 1.0
**Date**: August 24, 2025

---

## 1. API Design

This section details the key RESTful API endpoints, their methods, and expected payloads. All endpoints should be protected by authentication unless explicitly stated.

### 1.1. Authentication & User Management

*   **Endpoint**: `POST /auth/google`
    *   **Method**: `POST`
    *   **Description**: Initiates Google OAuth flow (handled by Supabase client-side).
    *   **Payload**: (No direct payload, client-side Supabase SDK handles redirection)
    *   **Response**: `Redirect` to Google for authentication.
*   **Endpoint**: `GET /auth/callback`
    *   **Method**: `GET`
    *   **Description**: Google OAuth callback (handled by Supabase internally). Frontend typically listens for the session change.
    *   **Payload**: (Parameters from Google, e.g., `code`, `state`)
    *   **Response**: `Redirect` to frontend with session, or `JSON` with user and session.
*   **Endpoint**: `GET /user`
    *   **Method**: `GET`
    *   **Description**: Fetches current authenticated user's profile and plan details.
    *   **Payload**: None
    *   **Response**: `200 OK`
        ```json
        {
          "id": "uuid-of-user",
          "email": "user@example.com",
          "current_plan": "Pro",
          "subscription_status": "active"
        }
        ```
*   **Endpoint**: `POST /auth/logout`
    *   **Method**: `POST`
    *   **Description**: Logs out the current user.
    *   **Payload**: None
    *   **Response**: `204 No Content`

### 1.2. Social Account Management

*   **Endpoint**: `GET /social-accounts/init-connect`
    *   **Method**: `GET`
    *   **Description**: Initiates the Ayrshare social account connection flow.
    *   **Payload**: None
    *   **Response**: `200 OK`
        ```json
        {
          "ayrshare_connect_url": "https://manage.ayrshare.com/link/profile?appId=..."
        }
        ```
*   **Endpoint**: `POST /social-accounts`
    *   **Method**: `POST`
    *   **Description**: Stores a newly connected social account using the profile key returned by Ayrshare's callback.
    *   **Payload**:
        ```json
        {
          "profile_key": "ayrshare-profile-key-123",
          "platform": "facebook",
          "account_name": "My Facebook Page"
        }
        ```
    *   **Response**: `201 Created`
        ```json
        {
          "id": "uuid-of-new-account",
          "platform": "facebook",
          "account_name": "My Facebook Page"
        }
        ```
*   **Endpoint**: `GET /social-accounts`
    *   **Method**: `GET`
    *   **Description**: Lists all social accounts connected by the current user.
    *   **Payload**: None
    *   **Response**: `200 OK`
        ```json
        [
          { "id": "uuid-1", "platform": "facebook", "account_name": "My Page" },
          { "id": "uuid-2", "platform": "twitter", "account_name": "@MyHandle" }
        ]
        ```
*   **Endpoint**: `DELETE /social-accounts/{id}`
    *   **Method**: `DELETE`
    *   **Description**: Disconnects a social account.
    *   **Payload**: None
    *   **Response**: `204 No Content`

### 1.3. Content Generation

*   **Endpoint**: `POST /content/generate`
    *   **Method**: `POST`
    *   **Description**: Generates social media content using Google Gemini based on a prompt.
    *   **Payload**:
        ```json
        {
          "prompt": "Idea for a post about backend development.",
          "tone": "professional and informative",
          "keywords": ["backend", "api", "database", "cloud"]
        }
        ```
    *   **Response**: `200 OK`
        ```json
        {
          "generated_content": "🚀 Dive deep into the backend! APIs, databases, and cloud infrastructure are the unseen heroes powering your favorite apps. #BackendDev #API #CloudComputing"
        }
        ```

### 1.4. Post Management

*   **Endpoint**: `POST /posts`
    *   **Method**: `POST`
    *   **Description**: Schedules a new social media post.
    *   **Payload**:
        ```json
        {
          "content": "This is my scheduled post content.",
          "image_url": "https://example.com/image.jpg", // Optional
          "scheduled_at": "2025-08-25T10:00:00Z", // ISO 8601 format
          "social_account_ids": ["uuid-1", "uuid-2"]
        }
        ```
    *   **Response**: `201 Created`
        ```json
        {
          "id": "uuid-of-new-post",
          "status": "scheduled",
          "scheduled_at": "2025-08-25T10:00:00Z"
        }
        ```
*   **Endpoint**: `GET /posts`
    *   **Method**: `GET`
    *   **Description**: Retrieves a list of all posts (scheduled, published, failed) for the current user. Supports query parameters for filtering/pagination.
    *   **Payload**: None
    *   **Response**: `200 OK`
        ```json
        [
          {
            "id": "uuid-post-1",
            "content": "Content 1",
            "status": "published",
            "scheduled_at": "...",
            "published_at": "...",
            "social_account_ids": ["uuid-1"]
          },
          {
            "id": "uuid-post-2",
            "content": "Content 2",
            "status": "scheduled",
            "scheduled_at": "...",
            "published_at": null,
            "social_account_ids": ["uuid-2", "uuid-3"]
          }
        ]
        ```
*   **Endpoint**: `GET /posts/{id}`
    *   **Method**: `GET`
    *   **Description**: Retrieves details for a specific post.
    *   **Payload**: None
    *   **Response**: `200 OK` (Similar to list item)
*   **Endpoint**: `PUT /posts/{id}`
    *   **Method**: `PUT`
    *   **Description**: Updates a scheduled post.
    *   **Payload**: (Partial or full post payload, same as `POST /posts`)
    *   **Response**: `200 OK`
*   **Endpoint**: `DELETE /posts/{id}`
    *   **Method**: `DELETE`
    *   **Description**: Cancels or deletes a post (only if status is 'scheduled' or 'draft').
    *   **Payload**: None
    *   **Response**: `204 No Content`

### 1.5. Subscription & Billing (Stripe)

*   **Endpoint**: `POST /stripe/create-checkout-session`
    *   **Method**: `POST`
    *   **Description**: Creates a Stripe Checkout session for a new subscription.
    *   **Payload**:
        ```json
        {
          "price_id": "price_12345", // Stripe Price ID
          "success_url": "https://your-app.com/dashboard?payment=success",
          "cancel_url": "https://your-app.com/dashboard?payment=cancelled"
        }
        ```
    *   **Response**: `200 OK`
        ```json
        {
          "checkout_url": "https://checkout.stripe.com/pay/cs_test_..."
        }
        ```
*   **Endpoint**: `POST /stripe/webhook`
    *   **Method**: `POST`
    *   **Description**: Internal endpoint for Stripe webhooks to update subscription status.
    *   **Payload**: (Stripe Event Object)
    *   **Response**: `200 OK` (Acknowledges receipt)

---

## 2. Data Models (Supabase - PostgreSQL)

This section outlines the essential database tables and their respective fields. Supabase handles `users` table for authentication, and we will extend it.

### 2.1. `users` (Managed by Supabase Auth, extended)

| Field                 | Type       | Constraints                                     | Description                                          |
| :-------------------- | :--------- | :---------------------------------------------- | :--------------------------------------------------- |
| `id`                  | `uuid`     | `PK`, `auth.uid()`                              | Primary key, links to Supabase Auth user.            |
| `email`               | `text`     | `UNIQUE`                                        | User's email address.                                |
| `created_at`          | `timestamptz` | `DEFAULT now()`                                 | Timestamp of user creation.                          |
| `stripe_customer_id`  | `text`     | `UNIQUE`, `NULLABLE`                            | Stripe Customer ID for billing.                      |
| `current_plan_id`     | `uuid`     | `FK` to `subscriptions.id`, `NULLABLE`          | Link to the user's active subscription.              |
| `account_status`      | `text`     | `DEFAULT 'active'`, `ENUM('active', 'inactive')` | User account status.                                 |

### 2.2. `social_accounts`

| Field                     | Type        | Constraints                               | Description                                          |
| :------------------------ | :---------- | :---------------------------------------- | :--------------------------------------------------- |
| `id`                      | `uuid`      | `PK`, `DEFAULT gen_random_uuid()`         | Primary key.                                         |
| `user_id`                 | `uuid`      | `FK` to `users.id`                        | User who owns this social account.                   |
| `platform`                | `text`      | `NOT NULL`, `ENUM('facebook', 'twitter', 'linkedin', 'instagram')` | Social media platform.                           |
| `account_name`            | `text`      | `NOT NULL`                                | Display name of the social account (e.g., page name, handle). |
| `ayrshare_profile_key`    | `text`      | `NOT NULL`, `UNIQUE`                      | Ayrshare's unique identifier for this connected account. |
| `created_at`              | `timestamptz` | `DEFAULT now()`                           | Timestamp of account connection.                     |

### 2.3. `posts`

| Field                   | Type        | Constraints                               | Description                                          |
| :---------------------- | :---------- | :---------------------------------------- | :--------------------------------------------------- |
| `id`                    | `uuid`      | `PK`, `DEFAULT gen_random_uuid()`         | Primary key.                                         |
| `user_id`               | `uuid`      | `FK` to `users.id`                        | User who created the post.                           |
| `content`               | `text`      | `NOT NULL`                                | The actual content of the social media post.         |
| `image_url`             | `text`      | `NULLABLE`                                | URL to an image for the post (stored in Supabase Storage or external CDN). |
| `scheduled_at`          | `timestamptz` | `NOT NULL`                                | When the post is scheduled to be published.          |
| `status`                | `text`      | `NOT NULL`, `ENUM('draft', 'scheduled', 'publishing', 'published', 'failed', 'cancelled')` | Current status of the post.                      |
| `ayrshare_post_id`      | `text`      | `NULLABLE`                                | Ayrshare's ID for the published post, for tracking.  |
| `created_at`            | `timestamptz` | `DEFAULT now()`                           | Timestamp of post creation.                          |
| `updated_at`            | `timestamptz` | `DEFAULT now()`                           | Timestamp of last update.                            |
| `published_at`          | `timestamptz` | `NULLABLE`                                | Actual timestamp when the post was published.        |
| `social_account_ids`    | `uuid[]`    | `NOT NULL`                                | An array of `social_accounts.id` to publish to.      |

### 2.4. `subscriptions`

| Field                      | Type        | Constraints                               | Description                                          |
| :------------------------- | :---------- | :---------------------------------------- | :--------------------------------------------------- |
| `id`                       | `uuid`      | `PK`, `DEFAULT gen_random_uuid()`         | Primary key.                                         |
| `user_id`                  | `uuid`      | `FK` to `users.id`                        | User associated with this subscription.              |
| `stripe_subscription_id`   | `text`      | `NOT NULL`, `UNIQUE`                      | Stripe's unique ID for the subscription.             |
| `stripe_price_id`          | `text`      | `NOT NULL`                                | Stripe's ID for the subscribed price plan.           |
| `status`                   | `text`      | `NOT NULL`, `ENUM('active', 'trialing', 'past_due', 'canceled', 'unpaid')` | Current status of the subscription.              |
| `current_period_start`     | `timestamptz` | `NULLABLE`                                | Start of the current billing period.                 |
| `current_period_end`       | `timestamptz` | `NULLABLE`                                | End of the current billing period.                   |
| `created_at`               | `timestamptz` | `DEFAULT now()`                           | Timestamp of subscription creation.                  |
| `updated_at`               | `timestamptz` | `DEFAULT now()`                           | Timestamp of last update.                            |

---

## 3. Business Logic

### 3.1. User Authentication & Onboarding

1.  **User Initiates Login**: Frontend calls Supabase client's `signInWithOAuth({ provider: 'google' })`.
2.  **Google OAuth Flow**: Supabase redirects the user to Google for authentication and consent.
3.  **Supabase Handles Callback**: Google redirects back to Supabase, which verifies the user, creates/updates the `auth.users` entry, and issues a JWT.
4.  **Session Establishment**: Supabase redirects back to the frontend with session information. The frontend stores the JWT.
5.  **User Profile Creation**: Upon first login, a Supabase database trigger on `auth.users` `INSERT` event can automatically create a corresponding entry in our `public.users` table, including `stripe_customer_id` as `NULL`.

### 3.2. Connecting Social Accounts

1.  **User Request**: Frontend calls `GET /social-accounts/init-connect`.
2.  **Backend Initiates Ayrshare Link**: A Supabase Edge Function (or backend service) receives the request. It securely calls Ayrshare's `/link/profile` API endpoint with the application ID and a `callbackUrl` pointing back to a specific frontend route (e.g., `https://your-app.com/dashboard/social-connect-callback`).
3.  **Frontend Redirection**: The backend returns `ayrshare_connect_url`. The frontend redirects the user to this URL.
4.  **Ayrshare & Social Auth**: User grants permissions on Ayrshare for the desired social platforms.
5.  **Ayrshare Callback**: Ayrshare redirects the user back to the frontend `callbackUrl` with query parameters like `profileKey` and `platform`.
6.  **Frontend Stores Account**: The frontend extracts `profileKey` and `platform` from the URL, then makes an authenticated `POST /social-accounts` API call to the backend.
7.  **Backend Stores**: The backend validates the request and stores the `user_id`, `platform`, `account_name`, and `ayrshare_profile_key` in the `social_accounts` table.

### 3.3. Content Generation with Google Gemini

1.  **User Input**: Frontend collects `prompt`, `tone`, and `keywords` from the user.
2.  **API Call**: Frontend makes an authenticated `POST /content/generate` request to the backend.
3.  **Gemini API Interaction**: The backend (Supabase Edge Function or dedicated service) securely calls the Google Gemini API with the combined prompt.
4.  **Response**: Gemini returns the generated text. The backend sends this text back to the frontend.
5.  **User Review**: Frontend displays the generated content for user review and editing.

### 3.4. Post Scheduling & Publishing with n8n & Ayrshare

1.  **User Schedules Post**: Frontend sends an authenticated `POST /posts` request with `content`, `image_url`, `scheduled_at`, and `social_account_ids`.
2.  **Backend Saves Post**: The backend saves the post details to the `posts` table with `status: 'scheduled'`.
3.  **Trigger n8n**: The backend then triggers an n8n webhook (e.g., `POST /n8n/webhook/schedule-post`) with the `post_id` and other relevant details.
4.  **n8n Workflow**:
    *   **Receive Webhook**: The n8n workflow starts upon receiving the webhook.
    *   **Wait Node**: It uses a "Wait" node to pause execution until the `scheduled_at` timestamp is reached.
    *   **Fetch Details**: Using a Supabase node or API call, n8n fetches the full `post` details and the `ayrshare_profile_key`s for the `social_account_ids` from the database.
    *   **Publish to Ayrshare**: It constructs the Ayrshare API request using the post content, image (if any), and the retrieved `ayrshare_profile_key`s. It then calls Ayrshare's `POST /post` endpoint.
    *   **Update Supabase**: Based on Ayrshare's response, n8n updates the `posts` table in Supabase, setting `status` to `'published'` or `'failed'`, `published_at`, and `ayrshare_post_id`.
    *   **Error Handling**: If Ayrshare fails, n8n logs the error and sets the post status to `'failed'`, potentially triggering notifications.

### 3.5. Subscription Management with Stripe

1.  **User Selects Plan**: Frontend calls `POST /stripe/create-checkout-session` with the `price_id` and success/cancel URLs.
2.  **Backend Creates Checkout Session**: The backend (Supabase Edge Function or service) uses the Stripe Node.js SDK to create a Checkout Session. It includes the `user_id` as metadata and the `stripe_customer_id` (if existing) to link the checkout to the user.
3.  **Frontend Redirection**: The backend returns `checkout_url`. The frontend redirects the user to Stripe Checkout.
4.  **Stripe Handles Payment**: User completes payment on Stripe.
5.  **Stripe Webhooks**: Stripe sends various events (e.g., `checkout.session.completed`, `customer.subscription.created`, `customer.subscription.updated`, `customer.subscription.deleted`) to our `POST /stripe/webhook` endpoint.
6.  **Backend Processes Webhooks**:
    *   **Verify Signature**: The backend verifies the Stripe webhook signature to ensure authenticity.
    *   **Update `users` Table**: For `checkout.session.completed` events, it extracts the `stripe_customer_id` and updates the `users` table for the corresponding `user_id`.
    *   **Upsert `subscriptions` Table**: For `customer.subscription.created`, `updated`, and `deleted` events, it updates the `subscriptions` table with the latest status, period dates, and other relevant information.
    *   **Feature Gating**: Based on the subscription status, the application grants or revokes access to features (enforced via RLS in Supabase and API logic).

---

## 4. Security

1.  **Google OAuth & Supabase Authentication**:
    *   Leverage Supabase's built-in Google OAuth provider for secure user authentication.
    *   All user-facing APIs must validate the incoming JWT provided by Supabase.
2.  **Row-Level Security (RLS)**:
    *   Implement RLS policies on all Supabase tables (`social_accounts`, `posts`, `subscriptions`) to ensure users can only access or modify their own data (e.g., `auth.uid() = user_id`).
3.  **API Key Management**:
    *   Store all sensitive API keys (Ayrshare, Gemini, Stripe, Supabase Service Role Key, n8n webhook URLs) as environment variables.
    *   Never expose these keys directly in client-side code.
    *   Use Supabase Secrets management for Edge Functions.
4.  **Stripe Webhook Security**:
    *   Always verify Stripe webhook signatures using your `STRIPE_WEBHOOK_SECRET` to prevent malicious actors from sending fake events.
5.  **Input Validation and Sanitization**:
    *   Validate and sanitize all incoming API payloads (e.g., content, dates, IDs) to prevent injection attacks, data integrity issues, and ensure data conforms to expected formats.
6.  **HTTPS Everywhere**:
    *   Ensure all communication between frontend, backend services, and third-party APIs (Ayrshare, Gemini, Stripe) occurs over HTTPS. Supabase and all mentioned services enforce this by default.
7.  **Rate Limiting**:
    *   Implement rate limiting on critical API endpoints (e.g., content generation, post creation) to prevent abuse and denial-of-service attacks.
8.  **Least Privilege Principle**:
    *   Grant only the necessary permissions to services and users. For instance, the Supabase Service Role Key should only be used in secure backend contexts (Edge Functions, dedicated servers) and should have carefully scoped database permissions.

---

## 5. Performance

1.  **Database Indexing**:
    *   Create indexes on frequently queried columns, especially foreign keys (`user_id` in `social_accounts`, `posts`, `subscriptions`) and columns used in `WHERE` clauses (e.g., `scheduled_at`, `status` in `posts`).
2.  **Asynchronous Processing with n8n**:
    *   Offload long-running or scheduled tasks (like social media posting to Ayrshare) to n8n workflows. This prevents blocking API responses and improves perceived performance.
3.  **Supabase Edge Functions for Latency**:
    *   Deploy API endpoints as Supabase Edge Functions for lower latency by running code closer to users globally. These are ideal for quick, stateless operations (e.g., content generation, Stripe checkout session creation).
4.  **Efficient Database Queries**:
    *   Use Supabase's PostgREST query capabilities for filtering, sorting, and pagination directly from the API, minimizing data transfer.
    *   Avoid `SELECT *` where only specific columns are needed.
    *   Utilize `JOIN`s efficiently when fetching related data.
5.  **Caching**:
    *   Cache frequently accessed read-only data (e.g., user's plan details, social account list) using in-memory caches or a dedicated caching service (e.g., Redis if a separate backend server is used, or client-side caching).
6.  **Monitoring & Logging**:
    *   Implement robust logging for API requests, n8n workflow executions, and database operations.
    *   Monitor Supabase metrics (database load, query performance) and n8n execution times to identify bottlenecks.
7.  **Optimize Image Handling**:
    *   Use Supabase Storage for storing images and apply image optimization (resizing, compression) before storing or serving. Use a CDN for faster delivery.

---

## 6. Code Examples

### 6.1. Supabase Client Initialization (Node.js/TypeScript for Backend Service/Edge Function)

```typescript
import { createClient } from '@supabase/supabase-js';

// Ensure these are set as environment variables (e.g., .env or Supabase Secrets)
const supabaseUrl = process.env.SUPABASE_URL!;
const supabaseServiceRoleKey = process.env.SUPABASE_SERVICE_ROLE_KEY!; // Use for secure backend operations

export const supabase = createClient(supabaseUrl, supabaseServiceRoleKey, {
  auth: {
    persistSession: false, // Not needed for service role key
  }
});

// Example for a Supabase Edge Function where the anon key and user's JWT might be used
// import { createClient } from 'npm:@supabase/supabase-js';
// export const supabaseClient = createClient(Deno.env.get('SUPABASE_URL')!, Deno.env.get('SUPABASE_ANON_KEY')!);
// You'd then use `supabaseClient.auth.getUser(req.headers.get('Authorization')?.split(' ')[1])` for user context.
```

### 6.2. Google Gemini Content Generation (Node.js/TypeScript)

This would typically be part of a Supabase Edge Function or a dedicated backend service.

```typescript
import { GoogleGenerativeAI } from "@google/generative-ai";

// Ensure GEMINI_API_KEY is an environment variable
const geminiApiKey = process.env.GEMINI_API_KEY!;
const genAI = new GoogleGenerativeAI(geminiApiKey);

/**
 * Generates social media content using Google Gemini.
 * @param prompt The core idea for the post.
 * @param tone The desired tone (e.g., 'professional', 'humorous').
 * @param keywords An array of keywords to include.
 * @returns Generated content as a string.
 */
export async function generateSocialContent(
  prompt: string,
  tone: string,
  keywords: string[]
): Promise<string> {
  try {
    const model = genAI.getGenerativeModel({ model: "gemini-pro" });
    const fullPrompt = `Generate a concise social media post (max 280 characters if possible) in a ${tone} tone. Focus on these keywords: ${keywords.join(", ")}. Here's the core idea: ${prompt}`;

    const result = await model.generateContent(fullPrompt);
    const response = await result.response;
    const text = response.text();
    return text;
  } catch (error) {
    console.error("Error generating content with Gemini:", error);
    throw new Error("Failed to generate content. Please try again.");
  }
}

// Example usage in an Edge Function handler (hypothetical)
// import { serve } from 'https://deno.land/std@0.178.0/http/server.ts';
// serve(async (req) => {
//   if (req.method !== 'POST') return new Response('Method Not Allowed', { status: 405 });
//   const { prompt, tone, keywords } = await req.json();
//   try {
//     const generatedContent = await generateSocialContent(prompt, tone, keywords);
//     return new Response(JSON.stringify({ generated_content: generatedContent }), {
//       headers: { 'Content-Type': 'application/json' },
//       status: 200,
//     });
//   } catch (error: any) {
//     return new Response(JSON.stringify({ error: error.message }), {
//       headers: { 'Content-Type': 'application/json' },
//       status: 500,
//     });
//   }
// });
```

### 6.3. Triggering n8n Webhook for Post Scheduling (Node.js/TypeScript)

This code would run after a `POST /posts` request successfully saves a post to Supabase.

```typescript
import axios from 'axios';

// Ensure N8N_SCHEDULE_POST_WEBHOOK_URL is an environment variable
const n8nSchedulePostWebhookUrl = process.env.N8N_SCHEDULE_POST_WEBHOOK_URL!;

/**
 * Triggers an n8n webhook to schedule a social media post.
 * @param postDetails Object containing post information.
 */
export async function triggerN8nPostSchedule(postDetails: {
  postId: string;
  userId: string;
  content: string;
  imageUrl?: string;
  scheduledAt: string; // ISO string
  socialAccountIds: string[];
}) {
  try {
    await axios.post(n8nSchedulePostWebhookUrl, postDetails, {
      headers: {
        'Content-Type': 'application/json',
      },
    });
    console.log(`n8n webhook triggered for post ${postDetails.postId}`);
  } catch (error) {
    console.error(`Error triggering n8n webhook for post ${postDetails.postId}:`, error);
    // In a production system, consider logging to an error tracking service or implementing a retry mechanism.
    throw new Error("Failed to trigger n8n post schedule workflow.");
  }
}
```

### 6.4. Stripe Webhook Handler (Node.js/TypeScript)

This example provides the core logic for handling Stripe webhooks. It assumes a serverless function (like a Supabase Edge Function) or a dedicated Node.js server setup with Express.

```typescript
import express from 'express';
import Stripe from 'stripe';
import { createClient } from '@supabase/supabase-js'; // Assuming this is already initialized as `supabase`

const app = express(); // If running in an Express server
const stripeSecretKey = process.env.STRIPE_SECRET_KEY!;
const stripeWebhookSecret = process.env.STRIPE_WEBHOOK_SECRET!;
const stripe = new Stripe(stripeSecretKey, { apiVersion: '2023-10-16' });

// Initialize Supabase client with service role key for backend operations
const supabaseUrl = process.env.SUPABASE_URL!;
const supabaseServiceRoleKey = process.env.SUPABASE_SERVICE_ROLE_KEY!;
const supabase = createClient(supabaseUrl, supabaseServiceRoleKey);

// Use raw body for webhook verification
// If using Express, use app.post('/stripe/webhook', express.raw({ type: 'application/json' }), ...)
export async function handleStripeWebhook(req: Request) { // For Supabase Edge Function, req is a Request object
    const sig = req.headers.get('stripe-signature');
    if (!sig) {
        return new Response('No Stripe-Signature header', { status: 400 });
    }

    let event: Stripe.Event;
    const rawBody = await req.text(); // Read raw body for verification

    try {
        event = stripe.webhooks.constructEvent(rawBody, sig, stripeWebhookSecret);
    } catch (err: any) {
        console.error(`Webhook signature verification failed: ${err.message}`);
        return new Response(`Webhook Error: ${err.message}`, { status: 400 });
    }

    try {
        switch (event.type) {
            case 'checkout.session.completed':
                const session = event.data.object as Stripe.Checkout.Session;
                const userId = session.metadata?.userId; // Passed in Stripe Checkout Session metadata

                if (userId && session.customer) {
                    // Update user's stripe_customer_id in Supabase
                    const { error } = await supabase
                        .from('users')
                        .update({ stripe_customer_id: session.customer as string })
                        .eq('id', userId);
                    if (error) {
                        console.error('Error updating user customer ID:', error);
                    }
                }
                // Optionally: Send welcome email, provision initial features
                break;

            case 'customer.subscription.created':
            case 'customer.subscription.updated':
                const subscription = event.data.object as Stripe.Subscription;
                const customerId = subscription.customer as string;

                const { data: userData, error: userFetchError } = await supabase
                    .from('users')
                    .select('id')
                    .eq('stripe_customer_id', customerId)
                    .single();

                if (userFetchError || !userData) {
                    console.error('User not found for Stripe customer:', customerId, userFetchError);
                    // This is a critical error, might need manual intervention or retry
                    return new Response('User not found.', { status: 400 });
                }

                // Upsert/update subscription in your Supabase 'subscriptions' table
                const { error: subUpsertError } = await supabase
                    .from('subscriptions')
                    .upsert({
                        stripe_subscription_id: subscription.id,
                        user_id: userData.id,
                        stripe_price_id: subscription.items.data[0].price.id,
                        status: subscription.status,
                        current_period_start: new Date(subscription.current_period_start * 1000).toISOString(),
                        current_period_end: new Date(subscription.current_period_end * 1000).toISOString(),
                        // Add any other relevant fields like trial_end, cancel_at_period_end etc.
                    }, { onConflict: 'stripe_subscription_id', ignoreDuplicates: false }); // `onConflict` ensures upsert

                if (subUpsertError) {
                    console.error('Error upserting subscription in Supabase:', subUpsertError);
                    return new Response('Internal server error updating subscription.', { status: 500 });
                }

                // Update user's current plan ID
                const { error: userUpdateError } = await supabase
                    .from('users')
                    .update({ current_plan_id: (await supabase.from('subscriptions').select('id').eq('stripe_subscription_id', subscription.id).single()).data?.id })
                    .eq('id', userData.id);
                if (userUpdateError) {
                    console.error('Error updating user current plan ID:', userUpdateError);
                }

                console.log(`Subscription ${subscription.id} status updated to ${subscription.status}.`);
                break;

            case 'customer.subscription.deleted':
                const deletedSubscription = event.data.object as Stripe.Subscription;
                const { error: deleteError } = await supabase
                    .from('subscriptions')
                    .update({ status: 'canceled' })
                    .eq('stripe_subscription_id', deletedSubscription.id);
                if (deleteError) {
                    console.error('Error marking subscription as canceled:', deleteError);
                }
                console.log(`Subscription ${deletedSubscription.id} marked as canceled.`);
                break;

            // Handle other critical event types as needed, e.g., 'invoice.payment_succeeded', 'invoice.payment_failed'
            default:
                console.log(`Unhandled event type ${event.type}`);
        }
    } catch (processError) {
        console.error(`Error processing Stripe event ${event.id}:`, processError);
        return new Response('Error processing event.', { status: 500 });
    }

    // Return a 200 response to acknowledge receipt of the event
    return new Response(JSON.stringify({ received: true }), { status: 200 });
}

// If using Express, you would typically have:
// app.listen(3000, () => console.log('Stripe webhook listener active on port 3000'));
```
