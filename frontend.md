# Frontend Implementation Guide: Social Media Automation Platform

**Version: 1.0**
**Date: August 24, 2025**

---

## 1. Document Header

This guide outlines the frontend implementation strategy for building a multi-platform social media posting and management application. It leverages a robust technical stack to deliver AI-powered content generation, automated workflows, and secure user management.

---

## 2. Component Architecture

The application will adopt a modular, component-based architecture using React (or a similar modern frontend framework) to ensure maintainability, scalability, and reusability.

**Core Components:**

*   **`App` (Root Component):** The entry point of the application, responsible for routing and global context providers.
*   **`AuthProvider`:** A React Context Provider wrapping the application to manage user authentication state using Supabase and Google OAuth.
*   **`Layout`:** A higher-order component or set of components (e.g., `Sidebar`, `Navbar`, `MainContent`) defining the overall application structure.
*   **`AuthPages`:**
    *   `LoginPage`: Handles user login via Google OAuth.
    *   `SignupPage`: Potentially for email/password, but primarily Google OAuth.
*   **`Dashboard`:** The main hub after authentication, presenting an overview of scheduled posts, analytics, and quick actions.
*   **`PostCreator`:**
    *   `ContentEditor`: Where users compose or edit post content.
    *   `AIGeneratorButton`: Triggers Google Gemini via backend for content suggestions.
    *   `PlatformSelector`: Allows selecting target social media platforms (Ayrshare).
    *   `Scheduler`: For setting post times.
    *   `MediaUploader`: For attaching images/videos.
*   **`ContentLibrary`:** Displays a list of drafted, scheduled, and published posts, fetched from Supabase. Includes filtering and search.
*   **`SubscriptionManager`:** Interfaces with Stripe via the backend to manage user subscriptions, display pricing, and handle checkout flows.
*   **`Settings`:** Allows users to manage their profile, connected social accounts (via Ayrshare), and potentially API keys.
*   **`NotificationSystem`:** A global component for displaying toast messages (success, error, info).

**Component Relationships & Data Flow:**

```
[App]
  ├── [AuthProvider] (Manages user session from Supabase/Google OAuth)
  │     ├── [Router]
  │           ├── /login --> [AuthPages]
  │           └── /      --> [Layout] (Protected Route)
  │                 ├── [Navbar]
  │                 ├── [Sidebar]
  │                 └── [MainContent]
  │                       ├── /dashboard      --> [Dashboard]
  │                       ├── /create         --> [PostCreator] (Interacts with Gemini, Ayrshare via backend)
  │                       ├── /library        --> [ContentLibrary] (Fetches from Supabase)
  │                       ├── /subscription   --> [SubscriptionManager] (Interacts with Stripe via backend)
  │                       └── /settings       --> [Settings] (Updates Supabase, Ayrshare connections)
  └── [NotificationSystem]
```

---

## 3. State Management

Effective state management is crucial for a responsive and scalable application. We will use a multi-pronged approach:

1.  **Local Component State (`useState`):**
    *   For managing UI-specific state within a single component (e.g., form input values, modal open/close status, loading indicators).

2.  **Global Application State (`Context API` or `Zustand/Jotai`):**
    *   **Authentication State:** Managed by a `React Context` (`AuthContext`) to provide user information (ID, email, subscription status) across the application, derived from Supabase's `onAuthStateChange` listener.
    *   **Theme/UI Preferences:** If applicable, managed by a Context.
    *   **Optional - Zustand/Jotai:** For more complex global state that requires frequent updates or is shared across many components (e.g., draft posts, global notifications queue). For this guide, `Context API` and `React Query` will handle most needs.

3.  **Server State (`React Query` / `SWR`):**
    *   **Primary Tool:** For all data fetching, caching, synchronization with backend APIs (Supabase, and our backend endpoints interacting with Ayrshare, Gemini, Stripe).
    *   `React Query` simplifies data fetching by handling loading states, error handling, retries, and intelligent caching, significantly reducing the amount of boilerplate code.
    *   It will manage states for:
        *   Lists of scheduled/published posts.
        *   User subscription details.
        *   Generated AI content drafts.
        *   Connected social media accounts.

**Example: `AuthContext` for Global User State**

```jsx
// src/contexts/AuthContext.jsx
import React, { createContext, useContext, useState, useEffect } from 'react';
import { supabase } from '../lib/supabaseClient'; // Our Supabase client instance

const AuthContext = createContext(null);

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const { data: authListener } = supabase.auth.onAuthStateChange(
      async (event, session) => {
        if (session) {
          // You might fetch additional user profile data from Supabase DB here
          // e.g., subscription status, connected social accounts.
          const { data: profile, error } = await supabase
            .from('profiles')
            .select('id, subscription_status, username')
            .eq('id', session.user.id)
            .single();

          if (error) {
            console.error('Error fetching user profile:', error);
            setUser({ ...session.user }); // Fallback to basic user info
          } else {
            setUser({ ...session.user, ...profile });
          }
        } else {
          setUser(null);
        }
        setLoading(false);
      }
    );

    return () => {
      authListener.subscription.unsubscribe();
    };
  }, []);

  const signInWithGoogle = async () => {
    const { error } = await supabase.auth.signInWithOAuth({
      provider: 'google',
      options: {
        redirectTo: window.location.origin + '/dashboard', // Or a specific redirect URL
      },
    });
    if (error) console.error('Error signing in with Google:', error.message);
  };

  const signOut = async () => {
    const { error } = await supabase.auth.signOut();
    if (error) console.error('Error signing out:', error.message);
  };

  return (
    <AuthContext.Provider value={{ user, loading, signInWithGoogle, signOut }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => useContext(AuthContext);
```

---

## 4. UI Design

The UI will prioritize clarity, efficiency, and a modern aesthetic suitable for a professional tool.

**Key Layout Considerations:**

*   **Responsive Design:** Utilizes a mobile-first approach, adapting layouts fluidly to different screen sizes. Flexbox and CSS Grid will be extensively used.
*   **Dashboard Layout:**
    *   **Fixed Sidebar:** On larger screens, a left-hand navigation sidebar for core modules (Dashboard, Create, Library, Subscription, Settings).
    *   **Persistent Navbar:** Top bar containing user profile, notifications, and possibly global search.
    *   **Main Content Area:** Dynamic area displaying module-specific content.
*   **Consistency:** Adherence to a defined design system (e.g., using a component library like Chakra UI, Material UI, or building custom components with Tailwind CSS) for typography, color palette, spacing, and component styles.
*   **Accessibility:** WCAG 2.1 guidelines will be followed, ensuring keyboard navigation, proper semantic HTML, and ARIA attributes where necessary.

**User Interactions:**

*   **Content Creation:**
    *   **Rich Text Editor:** A robust editor for drafting posts, supporting formatting, emojis, and media embeds.
    *   **AI Generation Flow:** Clear button to "Generate Content with AI," followed by a loading state, and then a display of AI-generated suggestions that can be directly inserted or refined.
    *   **Platform Selection:** Intuitive checkboxes or toggles to select target social platforms, with real-time character count/preview if possible.
*   **Feedback & Notifications:**
    *   **Loading Indicators:** Spinners, skeleton loaders, or progress bars for asynchronous operations (AI generation, API calls).
    *   **Toast Messages:** Non-intrusive notifications for success, error, or informational messages (e.g., "Post Scheduled Successfully!").
    *   **Form Validation:** Real-time feedback on invalid inputs.
*   **Subscription Management:** Clear pricing tables, a straightforward checkout flow (redirecting to Stripe Checkout or embedding elements), and immediate confirmation of subscription status updates.
*   **Drag-and-Drop:** For media uploads, if supported.
*   **Modals & Dialogs:** For critical actions like confirming post deletion, editing settings, or accepting terms.

---

## 5. API Integration

Frontend will primarily interact with *our backend service* (which itself orchestrates calls to Ayrshare, Gemini, Stripe, and uses Supabase). This approach ensures API key security, centralizes business logic, and allows for workflow automation via n8n.

**General Approach:**

1.  **Supabase Client:** For direct database interactions (e.g., fetching user-specific data, posts, drafts) and authentication.
2.  **Our Backend API Endpoints:** For all interactions with third-party services (Ayrshare, Gemini, Stripe) and complex workflows orchestrated by n8n. These endpoints will typically be `/api/v1/...` and handled by serverless functions (Supabase Edge Functions) or a dedicated backend service. `fetch` API or `axios` will be used for these calls.

**Specific Integrations:**

### 5.1. Supabase (Backend Database, Auth, Realtime)

*   **Authentication (Google OAuth):** Handled through `supabase.auth.signInWithOAuth({ provider: 'google' })`. Supabase manages the OAuth flow and provides user sessions.
*   **Database Operations:**
    *   Fetching data: `supabase.from('posts').select('*').eq('user_id', user.id);`
    *   Inserting data: `supabase.from('posts').insert({ title: 'New Post', content: '...' });`
    *   Updating data: `supabase.from('posts').update({ status: 'published' }).eq('id', postId);`
*   **Realtime Features:** Subscribing to database changes for immediate UI updates (e.g., new scheduled posts appearing in the Content Library).
    *   `supabase.from('posts').on('INSERT', payload => console.log('New post!', payload)).subscribe();`

```javascript
// src/lib/supabaseClient.js
import { createClient } from '@supabase/supabase-js';

const supabaseUrl = process.env.REACT_APP_SUPABASE_URL;
const supabaseAnonKey = process.env.REACT_APP_SUPABASE_ANON_KEY;

export const supabase = createClient(supabaseUrl, supabaseAnonKey);
```

### 5.2. Google Gemini (AI Content Generation)

The frontend will trigger a backend endpoint that communicates with Gemini.

*   **Frontend Action:** User clicks "Generate AI Content."
*   **API Call:** `POST /api/generate-content`
    *   **Request Body:** ` { "prompt": "Write a post about ...", "tone": "friendly", "length": "short" }`
    *   **Backend Role:** Receives the prompt, calls the Gemini API (potentially via n8n), and returns the generated text.

### 5.3. Ayrshare APIs (Social Media Posting)

Similar to Gemini, Ayrshare calls will be proxied through our backend.

*   **Frontend Action:** User clicks "Schedule Post" or "Post Now."
*   **API Call:** `POST /api/schedule-post`
    *   **Request Body:** `{ "content": "My post text", "mediaUrls": [], "platforms": ["facebook", "twitter"], "scheduleAt": "ISO Date String" }`
    *   **Backend Role:** Validates the request, calls the Ayrshare API (potentially via n8n), and stores the post details and status in Supabase.

### 5.4. Stripe (Payment Processing)

For subscriptions, we'll use Stripe Checkout or the Stripe Elements integration.

*   **Frontend Action:** User clicks "Subscribe" button on the Subscription page.
*   **API Call:** `POST /api/create-checkout-session`
    *   **Request Body:** `{ "priceId": "price_123...", "userId": "...", "quantity": 1 }`
    *   **Backend Role:** Creates a Stripe Checkout Session and returns its URL or `sessionId`.
    *   **Frontend Action:** Redirects the user to the Stripe Checkout URL or initializes Stripe Elements with the `sessionId`.
*   **Webhook Handling:** Stripe webhooks (handled by our backend/n8n) will update the user's `subscription_status` in Supabase upon successful payment.

### 5.5. n8n (Workflow Automation)

The frontend does not directly interact with n8n. Instead, our backend API endpoints will trigger n8n workflows via webhooks.

*   **Backend (e.g., Supabase Edge Function):**
    ```javascript
    // Example: Supabase Edge Function acting as our backend API
    import { serve } from 'std/server';

    serve(async (req) => {
      const { method, url } = req;
      const path = new URL(url).pathname;

      if (path === '/api/generate-content' && method === 'POST') {
        const { prompt, tone, length } = await req.json();
        // Trigger n8n webhook for Gemini
        const n8nResponse = await fetch('YOUR_N8N_GEMINI_WEBHOOK_URL', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ prompt, tone, length }),
        });
        const n8nResult = await n8nResponse.json();
        return new Response(JSON.stringify({ generatedContent: n8nResult.content }), {
          headers: { 'Content-Type': 'application/json' },
        });
      }
      // ... other API endpoints for Ayrshare, Stripe
      return new Response('Not Found', { status: 404 });
    });
    ```
*   **Frontend Perspective:** Simply calls `/api/generate-content` as if it were a direct API.

---

## 6. Testing Approach

A comprehensive testing strategy ensures the quality, reliability, and maintainability of the frontend application.

1.  **Unit Testing (Jest + React Testing Library):**
    *   **Purpose:** To test individual components and isolated utility functions in isolation.
    *   **Focus:**
        *   Rendering components correctly with given props.
        *   Handling component local state changes.
        *   Triggering event handlers (e.g., button clicks, input changes).
        *   Accessibility (e.g., checking for accessible names, roles).
    *   **Tools:** Jest for the test runner, React Testing Library for testing component behavior from a user's perspective.
    *   **Mocks:** Mocking API calls and external dependencies (e.g., `supabase` client, `fetch`) to ensure tests are fast and deterministic.

2.  **Integration Testing (React Testing Library):**
    *   **Purpose:** To verify that multiple components or layers of the application work correctly together.
    *   **Focus:**
        *   Interaction between parent and child components.
        *   Data flow through context or state management layers.
        *   Simple user flows (e.g., filling out a form and seeing the result displayed).
    *   **Tools:** React Testing Library.

3.  **End-to-End (E2E) Testing (Cypress / Playwright):**
    *   **Purpose:** To simulate real user scenarios and verify the entire application flow, from UI to backend services.
    *   **Focus:**
        *   User authentication (login, logout with Google OAuth).
        *   Complete content creation and scheduling workflow.
        *   Subscription purchase flow with Stripe.
        *   Data persistence and retrieval from Supabase.
    *   **Tools:** Cypress or Playwright. These tools allow writing tests that interact with the browser directly, observing network requests and manipulating the DOM.
    *   **Strategy:** Use test accounts and specific test data. Mock third-party APIs (Ayrshare, Gemini, Stripe) during E2E if their external services are not part of the E2E scope, or run against staging environments with real integrations.

4.  **Accessibility Testing (Lighthouse / axe-core):**
    *   **Purpose:** To ensure the application is usable by people with disabilities.
    *   **Tools:** Google Lighthouse (built into Chrome DevTools), axe-core library (can be integrated into unit/integration tests).
    *   **Focus:** Color contrast, keyboard navigation, semantic HTML, ARIA attributes, focus management.

5.  **Performance Testing (Lighthouse / Web Vitals):**
    *   **Purpose:** To monitor and optimize the application's loading speed and responsiveness.
    *   **Tools:** Google Lighthouse, monitoring Core Web Vitals (LCP, FID, CLS) in development and production.
    *   **Focus:** Bundle size, lazy loading, image optimization, efficient data fetching.

6.  **Visual Regression Testing (Optional - Chromatic / Storybook with Storyshots):**
    *   **Purpose:** To catch unintended UI changes (e.g., a button shifting position, a text style changing).
    *   **Tools:** Storybook for component isolation, Chromatic for cloud-based visual regression, or local tools like `jest-image-snapshot`.

---

## 7. Code Examples

Here are practical code examples for key components, assuming a React application with `React Query` for data fetching and the `AuthContext` from above.

### 7.1. Supabase Google OAuth Login Page

```jsx
// src/pages/LoginPage.jsx
import React from 'react';
import { useAuth } from '../contexts/AuthContext'; // Our AuthContext
import { useNavigate } from 'react-router-dom';
import { useEffect } from 'react';

const LoginPage = () => {
  const { user, loading, signInWithGoogle } = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    if (!loading && user) {
      navigate('/dashboard'); // Redirect if already logged in
    }
  }, [user, loading, navigate]);

  if (loading) {
    return <div className="min-h-screen flex items-center justify-center">Loading...</div>;
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-100">
      <div className="bg-white p-8 rounded-lg shadow-md w-full max-w-sm text-center">
        <h2 className="text-2xl font-bold mb-6">Sign In</h2>
        <button
          onClick={signInWithGoogle}
          className="w-full flex items-center justify-center bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-opacity-50"
        >
          <img src="/google-logo.svg" alt="Google logo" className="w-5 h-5 mr-2" />
          Sign in with Google
        </button>
        <p className="mt-4 text-sm text-gray-600">
          By signing in, you agree to our Terms of Service.
        </p>
      </div>
    </div>
  );
};

export default LoginPage;
```

### 7.2. Protected Dashboard Route

```jsx
// src/components/ProtectedRoute.jsx
import React from 'react';
import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const ProtectedRoute = () => {
  const { user, loading } = useAuth();

  if (loading) {
    return <div className="min-h-screen flex items-center justify-center">Loading authentication...</div>;
  }

  return user ? <Outlet /> : <Navigate to="/login" replace />;
};

export default ProtectedRoute;

// src/App.js (Router setup)
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { AuthProvider } from './contexts/AuthContext';
import ProtectedRoute from './components/ProtectedRoute';
import LoginPage from './pages/LoginPage';
import DashboardPage from './pages/DashboardPage'; // Example page
import PostCreatorPage from './pages/PostCreatorPage';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

const queryClient = new QueryClient();

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <Router>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route element={<ProtectedRoute />}>
              <Route path="/dashboard" element={<DashboardPage />} />
              <Route path="/create" element={<PostCreatorPage />} />
              {/* Other protected routes */}
            </Route>
            <Route path="*" element={<Navigate to="/dashboard" replace />} /> {/* Default redirect */}
          </Routes>
        </Router>
      </AuthProvider>
    </QueryClientProvider>
  );
}

export default App;
```

### 7.3. Post Creator Component (Gemini & Ayrshare Integration)

This example demonstrates how the frontend interacts with our backend endpoints for AI content generation and post scheduling.

```jsx
// src/pages/PostCreatorPage.jsx
import React, { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useAuth } from '../contexts/AuthContext';
import { useNavigate } from 'react-router-dom';
import { supabase } from '../lib/supabaseClient'; // Our Supabase client

const PostCreatorPage = () => {
  const { user } = useAuth();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [postContent, setPostContent] = useState('');
  const [mediaUrls, setMediaUrls] = useState([]); // Assuming media upload is separate
  const [selectedPlatforms, setSelectedPlatforms] = useState([]);
  const [scheduleTime, setScheduleTime] = useState('');
  const [aiPrompt, setAiPrompt] = useState('');

  // 1. AI Content Generation (calls our backend which triggers n8n/Gemini)
  const generateAiContentMutation = useMutation({
    mutationFn: async (prompt) => {
      const response = await fetch('/api/generate-content', { // Our backend endpoint
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${await supabase.auth.getSession().then(s => s.data.session.access_token)}` // Secure endpoint
        },
        body: JSON.stringify({ prompt, userId: user.id }),
      });
      if (!response.ok) {
        throw new Error('Failed to generate AI content');
      }
      return response.json();
    },
    onSuccess: (data) => {
      setPostContent(prev => prev + '\n' + data.generatedContent);
      alert('AI content generated!');
    },
    onError: (error) => {
      console.error('AI generation error:', error);
      alert(`Error generating AI content: ${error.message}`);
    },
  });

  // 2. Schedule Post (calls our backend which triggers n8n/Ayrshare)
  const schedulePostMutation = useMutation({
    mutationFn: async (postData) => {
      const response = await fetch('/api/schedule-post', { // Our backend endpoint
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${await supabase.auth.getSession().then(s => s.data.session.access_token)}` // Secure endpoint
        },
        body: JSON.stringify(postData),
      });
      if (!response.ok) {
        throw new Error('Failed to schedule post');
      }
      return response.json();
    },
    onSuccess: () => {
      alert('Post scheduled successfully!');
      queryClient.invalidateQueries(['posts']); // Invalidate cache to refetch posts
      navigate('/library'); // Go to content library
    },
    onError: (error) => {
      console.error('Post scheduling error:', error);
      alert(`Error scheduling post: ${error.message}`);
    },
  });

  const handleGenerateAI = () => {
    if (!aiPrompt.trim()) {
      alert('Please enter a prompt for AI generation.');
      return;
    }
    generateAiContentMutation.mutate(aiPrompt);
  };

  const handleSchedulePost = () => {
    if (!postContent.trim() || selectedPlatforms.length === 0 || !scheduleTime) {
      alert('Please fill in content, select platforms, and schedule time.');
      return;
    }

    const postData = {
      userId: user.id,
      content: postContent,
      mediaUrls, // Attach uploaded media URLs
      platforms: selectedPlatforms,
      scheduleAt: new Date(scheduleTime).toISOString(),
    };
    schedulePostMutation.mutate(postData);
  };

  return (
    <div className="container mx-auto p-4">
      <h1 className="text-3xl font-bold mb-6">Create New Post</h1>

      {/* AI Content Generator */}
      <div className="mb-8 p-6 bg-blue-50 rounded-lg shadow-sm">
        <h2 className="text-xl font-semibold mb-3 text-blue-800">Generate Content with AI (Google Gemini)</h2>
        <textarea
          className="w-full p-3 border border-blue-300 rounded-md focus:ring-blue-500 focus:border-blue-500 mb-3"
          rows="3"
          placeholder="Enter a prompt for AI (e.g., 'Write a short, engaging post about the benefits of morning routines')"
          value={aiPrompt}
          onChange={(e) => setAiPrompt(e.target.value)}
        />
        <button
          onClick={handleGenerateAI}
          disabled={generateAiContentMutation.isPending}
          className="bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 disabled:opacity-50"
        >
          {generateAiContentMutation.isPending ? 'Generating...' : 'Generate AI Content'}
        </button>
        {generateAiContentMutation.isError && (
          <p className="text-red-500 mt-2">Error: {generateAiContentMutation.error.message}</p>
        )}
      </div>

      {/* Main Post Editor */}
      <div className="mb-6">
        <label htmlFor="postContent" className="block text-lg font-medium text-gray-700 mb-2">
          Post Content
        </label>
        <textarea
          id="postContent"
          className="w-full p-4 border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500"
          rows="10"
          placeholder="Write your amazing post here..."
          value={postContent}
          onChange={(e) => setPostContent(e.target.value)}
        />
      </div>

      {/* Platform Selection */}
      <div className="mb-6">
        <label className="block text-lg font-medium text-gray-700 mb-2">
          Select Platforms (Ayrshare)
        </label>
        <div className="flex gap-4">
          {['facebook', 'twitter', 'linkedin', 'instagram'].map(platform => (
            <label key={platform} className="inline-flex items-center">
              <input
                type="checkbox"
                className="form-checkbox h-5 w-5 text-indigo-600"
                checked={selectedPlatforms.includes(platform)}
                onChange={(e) => {
                  if (e.target.checked) {
                    setSelectedPlatforms([...selectedPlatforms, platform]);
                  } else {
                    setSelectedPlatforms(selectedPlatforms.filter(p => p !== platform));
                  }
                }}
              />
              <span className="ml-2 capitalize">{platform}</span>
            </label>
          ))}
        </div>
      </div>

      {/* Schedule Time */}
      <div className="mb-8">
        <label htmlFor="scheduleTime" className="block text-lg font-medium text-gray-700 mb-2">
          Schedule Time
        </label>
        <input
          type="datetime-local"
          id="scheduleTime"
          className="p-3 border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500"
          value={scheduleTime}
          onChange={(e) => setScheduleTime(e.target.value)}
        />
      </div>

      <button
        onClick={handleSchedulePost}
        disabled={schedulePostMutation.isPending}
        className="bg-indigo-600 text-white py-3 px-6 rounded-md text-lg hover:bg-indigo-700 disabled:opacity-50"
      >
        {schedulePostMutation.isPending ? 'Scheduling...' : 'Schedule Post'}
      </button>
      {schedulePostMutation.isError && (
        <p className="text-red-500 mt-2">Error: {schedulePostMutation.error.message}</p>
      )}
    </div>
  );
};

export default PostCreatorPage;
```

### 7.4. Subscription Manager (Stripe Integration)

This example outlines the interaction for creating a Stripe checkout session.

```jsx
// src/pages/SubscriptionManagerPage.jsx
import React from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { useAuth } from '../contexts/AuthContext';
import { supabase } from '../lib/supabaseClient';

const SubscriptionManagerPage = () => {
  const { user } = useAuth();

  // Fetch user's current subscription status from Supabase profile
  const { data: profile, isLoading: isProfileLoading, error: profileError } = useQuery({
    queryKey: ['userProfile', user?.id],
    queryFn: async () => {
      const { data, error } = await supabase
        .from('profiles')
        .select('subscription_status')
        .eq('id', user.id)
        .single();
      if (error) throw error;
      return data;
    },
    enabled: !!user?.id, // Only run if user ID is available
  });

  // Stripe Checkout Session Creation
  const createCheckoutSessionMutation = useMutation({
    mutationFn: async (priceId) => {
      const response = await fetch('/api/create-checkout-session', { // Our backend endpoint
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${await supabase.auth.getSession().then(s => s.data.session.access_token)}`
        },
        body: JSON.stringify({ priceId, userId: user.id }),
      });
      if (!response.ok) {
        throw new Error('Failed to create checkout session');
      }
      return response.json();
    },
    onSuccess: (data) => {
      window.location.href = data.checkoutUrl; // Redirect to Stripe Checkout
    },
    onError: (error) => {
      console.error('Checkout error:', error);
      alert(`Error starting subscription: ${error.message}`);
    },
  });

  const handleSubscribe = (priceId) => {
    if (!user) {
      alert('Please log in to subscribe.');
      return;
    }
    createCheckoutSessionMutation.mutate(priceId);
  };

  if (isProfileLoading) return <div className="p-4">Loading subscription status...</div>;
  if (profileError) return <div className="p-4 text-red-600">Error: {profileError.message}</div>;

  const subscriptionStatus = profile?.subscription_status || 'free';

  return (
    <div className="container mx-auto p-4">
      <h1 className="text-3xl font-bold mb-6">Manage Your Subscription</h1>

      {subscriptionStatus === 'active' ? (
        <div className="p-6 bg-green-50 rounded-lg shadow-sm text-center">
          <p className="text-xl font-semibold text-green-800">🎉 You are currently on an Active Plan!</p>
          <p className="mt-2 text-gray-700">Enjoy all premium features.</p>
          {/* Add a button to manage billing portal if desired */}
          {/* <button className="mt-4 bg-gray-600 text-white py-2 px-4 rounded-md hover:bg-gray-700">
            Manage Billing
          </button> */}
        </div>
      ) : (
        <div className="grid md:grid-cols-2 gap-8">
          {/* Free Plan (if applicable) */}
          <div className="border border-gray-300 rounded-lg p-6 text-center shadow-md">
            <h2 className="text-2xl font-bold mb-3">Basic Plan</h2>
            <p className="text-4xl font-bold mb-4">$0<span className="text-lg font-normal">/month</span></p>
            <ul className="list-disc list-inside text-left mx-auto max-w-xs mb-6 text-gray-700">
              <li>Limited AI generations</li>
              <li>1 social profile</li>
              <li>Basic scheduling</li>
            </ul>
            <button
              disabled
              className="w-full bg-gray-400 text-white py-3 px-6 rounded-md text-lg cursor-not-allowed"
            >
              Current Plan
            </button>
          </div>

          {/* Premium Plan */}
          <div className="border border-indigo-500 rounded-lg p-6 text-center shadow-lg bg-indigo-50">
            <h2 className="text-2xl font-bold mb-3 text-indigo-800">Pro Plan</h2>
            <p className="text-4xl font-bold mb-4 text-indigo-600">$29<span className="text-lg font-normal">/month</span></p>
            <ul className="list-disc list-inside text-left mx-auto max-w-xs mb-6 text-gray-700">
              <li>Unlimited AI generations</li>
              <li>5 social profiles</li>
              <li>Advanced analytics</li>
              <li>Priority support</li>
            </ul>
            <button
              onClick={() => handleSubscribe('price_123_PRO_PLAN')} // Replace with actual Stripe Price ID
              disabled={createCheckoutSessionMutation.isPending || subscriptionStatus === 'active'}
              className="w-full bg-indigo-600 text-white py-3 px-6 rounded-md text-lg hover:bg-indigo-700 disabled:opacity-50"
            >
              {createCheckoutSessionMutation.isPending ? 'Redirecting...' : 'Upgrade to Pro'}
            </button>
            {createCheckoutSessionMutation.isError && (
              <p className="text-red-500 mt-2">Error: {createCheckoutSessionMutation.error.message}</p>
            )}
          </div>
        </div>
      )}
    </div>
  );
};

export default SubscriptionManagerPage;
```
