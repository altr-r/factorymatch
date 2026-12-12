# FactoryMatch Frontend Decisions and Design Philosophy

Last updated: 12 December 2026  
Repository state checked: `main` at `d22b465`

This document records the current frontend direction for FactoryMatch. It separates decisions that are already implemented from decisions that are agreed but still need wiring. Teammates should follow this document when adding or replacing frontend pages.

Arafat Rahman Siam sets the frontend design philosophy for the team. Frontend work does not need to wait for separate teammate design approval before following the direction recorded here.

## 1. Product character

FactoryMatch is a B2B manufacturing sourcing workspace for Bangladesh. The interface should feel:

- trustworthy and operational;
- clear enough for buyers, manufacturers, and admins to understand their next action;
- specific to manufacturing sourcing rather than a generic SaaS dashboard;
- honest about what is implemented and what is still planned;
- calm and information-dense without becoming visually heavy.

The public home page should show the product workflow directly through interface previews: workshop search, capabilities, previous work, shortlisting, RFQs, quotations, and the order record. Do not replace this with generic stock photography, invented customer logos, fake statistics, fake testimonials, or unsupported claims.

The application itself is a workspace, not a marketing site. Inside the app, prioritize:

1. the user's current task;
2. the status of the RFQ, workshop, quotation, or order;
3. the next valid action;
4. supporting history and metadata.

## 2. Technology decisions

| Area | Decision |
| --- | --- |
| Framework | React 19 |
| Build tool | Vite 8 |
| Language | JavaScript with `.jsx` files; not TypeScript |
| Routing | React Router 7 using `react-router`; not the legacy `react-router-dom` package |
| Styling | Tailwind CSS v4 through `@tailwindcss/vite` |
| Server state | TanStack Query 5 |
| Icons | `lucide-react` |
| HTTP transport | Native `fetch` wrapper; no Axios |
| Client auth state | React context |
| Planned token storage | JWT in `localStorage` |
| API base URL | `VITE_API_URL`, defaulting locally to `http://localhost:8080` |
| Frontend dev port | `5173` |

No Redux or other global state library is part of the current design. Server data belongs in TanStack Query. Auth/session state belongs in `AuthContext`. Short-lived interface state, such as whether the mobile navigation drawer is open, stays in the component that owns it.

No component library has been adopted. Shared interface patterns should be built from the existing tokens and components before adding another dependency.

## 3. Frontend architecture

### 3.1 One route registry

`frontend/src/routes/registry.js` is the single source of truth for pages.

Each registry entry records:

- route ID and path;
- navigation label and group;
- allowed roles;
- icon;
- FactoryMatch feature number;
- backend status: `ready`, `partial`, or `planned`;
- whether the page appears in navigation;
- shell type: public/auth/app;
- owner;
- description;
- next implementation step.

React Router routes, sidebar navigation, page shells, and the home page build-status section read from this registry. Do not duplicate a page's path, label, roles, owner, or status in another list.

When a backend feature lands or a page becomes functional, update the registry status and next step in the same change.

### 3.2 Three page surfaces

FactoryMatch has three deliberate surfaces:

1. **Public home** — explains the sourcing workflow and shows a product-interface preview.
2. **Authentication pages** — sign-in and registration use a split layout with explanation on one side and the form on the other.
3. **Application workspace** — buyer, manufacturer, and admin pages use the shared `AppShell`.

Do not create one-off page layouts for individual features. New application pages should use `AppShell` and either replace their `PageShell` placeholder or compose real feature content inside the same shell.

### 3.3 Application shell

The application shell provides:

- a 272px deep-navy sidebar on large screens;
- navigation grouped as Discover, Buyer, Manufacturer, and Admin;
- a sticky white top bar;
- a mobile navigation drawer below the large breakpoint;
- a skip-to-content link;
- a consistent content area with responsive horizontal padding.

Navigation items come from the registry. Active navigation uses a white background with navy text. Inactive items use translucent white text on the navy sidebar.

### 3.4 Page shells and feature replacement

Unimplemented pages currently render `PageShell`. A page shell shows:

- navigation group and feature number;
- backend status;
- page title and description;
- next implementation step;
- access roles;
- owner;
- a short implementation checklist.

Placeholders are intentional. Replace them feature by feature when the corresponding backend and auth/API foundations are ready. Do not delete a placeholder merely because it is not yet functional, and do not build a disconnected mock page that pretends to work.

Feature-specific code may live under `frontend/src/features/<feature>/`, as the RFQ status work does. Shared transport, auth, layout, and design primitives should not be duplicated inside feature folders.

### 3.5 Authentication and authorization

The agreed auth shape is:

- `AuthContext` exposes the current user, loading state, login, register, and logout;
- the JWT is stored in `localStorage`;
- session restoration uses the backend current-user endpoint;
- `ProtectedRoute` handles loading, signed-out, and wrong-role interface states;
- role metadata comes from the route registry.

Frontend route protection is a user-experience boundary only. It is not the security boundary. The Go backend must continue to enforce authentication, role, ownership, invitation, and account-status rules on every API route.

### 3.6 API and server-state rules

The shared API client belongs in `frontend/src/services/api.js`.

It should:

- read the base URL from `VITE_API_URL`;
- use native `fetch`;
- attach `Authorization: Bearer <token>` when a token exists;
- send and receive JSON where appropriate;
- convert the backend's `{ "error": "..." }` response into a thrown error with that message;
- expose one function per backend endpoint, grouped by feature.

Pages should consume API functions through TanStack Query:

- `useQuery` for reads;
- `useMutation` for writes;
- query invalidation after mutations that change displayed server data;
- explicit loading, empty, error, and success states.

TanStack Query manages caching and request state. It does not replace the `fetch` transport layer.

## 4. Visual design philosophy

### 4.1 Overall look

The visual system is light, structured, and industrial without becoming dark or decorative.

- Light cloud background for the application canvas.
- White surfaces for forms, cards, tables, and panels.
- Deep navy for the sidebar, major headings, and high-emphasis sections.
- Blue for primary actions and focus.
- Teal as a restrained workflow/progress accent.
- Thin blue-grey borders instead of heavy shadows.
- Rounded corners, generally 8px for controls and 16px for major panels.
- Soft, wide shadows only where elevation needs to be clear, such as the home product preview and auth form.

Avoid violet/purple gradients, glassmorphism, decorative blobs, excessive shadows, and generic startup-style illustration. The product workflow is the visual subject.

### 4.2 Color tokens

Design tokens live in `frontend/src/index.css` under Tailwind's `@theme`.

| Token | Value | Use |
| --- | --- | --- |
| `navy` | `#142d4e` | Headings, sidebar surfaces, high-emphasis panels |
| `navy-deep` | `#0d2039` | Sidebar and footer background |
| `brand` | `#2563eb` | Primary actions, active accents, focus |
| `brand-dark` | `#1d4ed8` | Primary hover and strong links |
| `teal` | `#0f766e` | Workflow and progress accent |
| `cloud` | `#f4f7fa` | Page background and muted panels |
| `surface` | `#ffffff` | Cards, forms, tables, top bar |
| `ink` | `#16283f` | Primary text |
| `muted` | `#5b6b7f` | Secondary text |
| `line` | `#d9e2ec` | Borders and dividers |
| `success` | `#15803d` | Successful or verified states |
| `warning` | `#b45309` | Warning or partial states |

Use tokens instead of introducing near-duplicate hex values in components. Status colors should communicate state, not decorate the page.

### 4.3 Typography

The typeface is Inter, with system sans-serif fallbacks.

Typography rules:

- Large headings use semibold weight and tight tracking.
- Body text should remain readable at 15–18px depending on context.
- Secondary text uses the muted token rather than reduced opacity alone.
- Labels and navigation use medium or semibold weight.
- Avoid all-caps labels except where a short status or metadata label genuinely benefits from them.
- Keep line lengths controlled; explanatory text should not stretch across the full workspace.

### 4.4 Layout and spacing

The public content wrapper is capped at 1280px. Its side gutters grow at larger breakpoints.

Application content is capped by the page composition rather than stretched indefinitely. Current page shells use a maximum width of about 1024px, with the main explanation and next-step panel arranged in two columns on large screens.

Spacing should create clear groups:

- page title and description together;
- status and metadata close to the title;
- actions close to the content they affect;
- history and secondary details below the primary task;
- generous separation between major sections.

Do not fill empty space with unrelated cards. Empty or planned states should explain the next step plainly.

### 4.5 Controls and components

Current shared patterns include:

- `.btn` for primary, secondary, and light buttons;
- `.text-link` for inline actions;
- `.linked-card` for cards that navigate;
- `.nav-link` for navigation interactions;
- status pills for backend readiness;
- Lucide icons paired with visible text labels.

Controls should have a minimum height of about 44px. Text inputs in auth forms are 48px high. Focus must remain visible with a blue outline or ring.

Icons support labels; they should not replace labels where the action could be ambiguous.

### 4.6 Responsive behavior

The frontend must work at mobile, tablet, and desktop widths.

- The sidebar becomes a drawer below the large breakpoint.
- Public hero content stacks before it becomes cramped.
- Auth explanation and form stack on smaller screens.
- Page-shell metadata moves below the main content on smaller screens.
- Buttons may become full-width or stack when horizontal space is limited.
- Tables and comparison views need a deliberate small-screen treatment rather than accidental page overflow.

Check important pages at approximately 390px, 768px, 1024px, and 1440px before merging visual changes.

## 5. Motion philosophy

Motion should explain state or give immediate feedback. It should not decorate every route change.

Current rules:

- One restrained entrance sequence on the public home hero.
- One product-preview settle animation.
- One RFQ pipeline fill on the home page.
- No route-change animation.
- Buttons scale to `0.97` while pressed.
- Linked cards lift by 2px on hover and scale slightly while pressed.
- Navigation items have a small pressed-state scale.
- Hover motion only applies on devices with hover and a fine pointer.
- Transitions name exact properties instead of using `transition: all`.
- Ordinary interface transitions stay under 300ms.
- The mobile drawer uses a short transform/opacity transition.
- `prefers-reduced-motion` disables entrance movement and removes transform-based press feedback.

Do not add looping animation, parallax, animated gradients, or motion that delays access to controls.

## 6. Content and status honesty

Interface copy should use concrete manufacturing and sourcing language:

- workshop;
- capability;
- shortlist;
- RFQ;
- technical drawing;
- invitation;
- quotation;
- award;
- manufacturing order;
- sample;
- production milestone;
- inspection;
- delivery and acceptance.

Avoid vague claims such as “revolutionize manufacturing” unless the sentence also explains the actual workflow.

Backend status language has a specific meaning:

- **Backend ready** — the endpoints needed for the page exist.
- **Backend partial** — some endpoints exist, but an important workflow link is missing.
- **Backend planned** — the main backend feature is not implemented yet.

“Backend ready” does not mean the frontend page is wired. The registry next step should make that distinction clear.

Do not invent:

- workshop counts;
- response times;
- customer names;
- testimonials;
- success rates;
- prices;
- production capacity;
- verification claims beyond what the backend records.

## 7. Accessibility decisions

The current foundation includes:

- skip-to-content links;
- semantic `header`, `nav`, `main`, `section`, and `footer` landmarks;
- labelled navigation;
- visible focus states;
- form labels connected to inputs;
- autocomplete attributes on auth fields;
- aria labels on icon-only navigation controls;
- `aria-expanded` on the mobile navigation button;
- reduced-motion support;
- minimum practical touch target heights.

New pages should preserve these patterns. Status must not be communicated by color alone; pair color with text and, where useful, an icon.

## 8. Current implementation state

As of `main` at `d22b465`:

### Implemented

- Vite, React, Tailwind, React Router, and TanStack Query are wired.
- Public home page is designed.
- Auth page shells exist.
- `AppShell` and mobile navigation exist.
- Route registry drives routes, navigation, page shells, and build status.
- Design tokens, shared button/link/card patterns, focus states, and motion rules exist in `index.css`.
- RFQ status frontend code exists under `frontend/src/features/rfq-status/`.

### Not yet implemented

- Auth form submission.
- Session restoration.
- Real `AuthContext` user/token state.
- `ProtectedRoute` enforcement.
- Shared API client implementation in `frontend/src/services/api.js`.
- Most feature pages still render placeholders.
- The RFQ status panel cannot currently be used because `AuthContext` returns `user: null` and does not provide a token.

### Known documentation drift

- Some registry entries still describe 2.1 and 2.5 as planned even though their backend endpoints now exist.
- Some notes still say backend CORS must add `PATCH`; that backend gap has been fixed.
- `frontend/src/services/api.js` still contains an older endpoint TODO map.
- `frontend/README.md` is still the stock Vite README and does not describe FactoryMatch.

These are documentation/status updates to make during the next frontend foundation change, not reasons to redesign the interface.

## 9. Rules for teammates adding frontend features

Before opening a frontend pull request:

1. Start from the latest `main`.
2. Use one branch for the feature.
3. Add or update the page in `registry.js`; do not create a second route list.
4. Use `AppShell` for application pages.
5. Use existing color, typography, spacing, button, card, and status patterns.
6. Use Lucide icons with visible labels where needed.
7. Put shared API calls in `services/api.js`; use TanStack Query in pages.
8. Build loading, empty, error, success, and unauthorized states.
9. Keep backend authorization as the security boundary.
10. Update registry status, owner, description, and next step when they change.
11. Run lint and production build.
12. Check the page at mobile, tablet, and desktop widths.
13. Do not introduce TypeScript, Axios, Redux, a component library, or a new visual theme without an explicit team decision recorded here.

## 10. Next frontend foundation step

The next frontend step is not another redesign. It is wiring the existing foundation:

1. Implement the shared `fetch` API client.
2. Implement login, registration, logout, and session restoration.
3. Make `AuthContext` provide the real user and token.
4. Enforce `ProtectedRoute` loading, signed-out, and wrong-role states.
5. Update stale registry and API TODO notes for 2.1, 2.5, and CORS `PATCH`.
6. Replace the stock frontend README.
7. Then connect pages whose backend endpoints already exist, beginning with workshop search/profile, shortlisting, buyer profile/history, RFQ creation/status, manufacturer workshop/photos, and admin verification/user access.

The design philosophy remains the same during that work: one registry, one app shell, honest status, concrete workflow language, restrained motion, and real product data instead of decorative filler.
