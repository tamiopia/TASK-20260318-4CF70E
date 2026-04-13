# Frontend Design Specification

## Overview
This document outlines the architectural patterns, styling guidelines, and state management for the Vue 3 frontend of the Pharmaceutical Platform.

## Directory Structure
`frontend/src/`
- `/api`: Fetch abstractions, HTTP interceptors, and chunked upload drivers.
- `/assets`: Static resources, images, global `index.css`.
- `/components`: Reusable generic UI components.
- `/layouts`: Application shells mapping to authentication states.
  - `AuthLayout.vue`: Minimalist layout for login.
  - `AppLayout.vue`: Sidebar and top-navigation shell for the authorized workspace.
- `/modules`: Domain-driven feature slicing (e.g., Auth, Recruitment, Compliance, Cases, Audits). Each module encapsulates its own Views and feature-specific components.
- `/router`: `vue-router` definitions with robust global intercept guards enforcing RBAC capabilities.
- `/stores`: Pinia state management modules.

## State Management (Pinia)
State is segregated by operational context:
- `useAuthStore`: Manages JWT tokens, session validity, User Profile context, and RBAC permission checks.
- `useWorkspaceStore`: Holds heavily scoped domain data (Candidates, Positions, Audit events). It serves as a local cache to prevent redundant API polling across sibling module views.
- `useAdminStore`: Manages organization hierarchies (Institutions, Departments, Teams) and visible users within the scoped perimeter.

## Styling & Theming
### UI Framework
We exclusively utilize **Element Plus** as our component foundation to ensure strict, professional, and accessible consistency.

### Primary Color Scheme
- **Primary Color:** `--el-color-primary` (Pharmaceutical Blue: `#409EFF`)
- **Success Color:** `--el-color-success` (Green: `#67C23A`)
- **Warning Color:** `--el-color-warning` (Orange: `#E6A23C`)
- **Danger/Error Color:** `--el-color-danger` (Red: `#F56C6C` - Dedicated to critical medication purchase restriction violations and expiry warnings)

### Layout Principles
- **Dynamic Feedback:** Hover effects on data tables, explicit Loading spinners (`v-loading`) during async network calls, and `ElMessage` / `ElNotification` toasts for fast interaction loops.
- **Clean Aesthetic:** Cards utilize flat designs with light borders and subtle shadows (`box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1)`).
- **Responsive:** Sidebar collapses on mobile thresholds, metric grids utilize `<el-row :gutter="20">` to reflow elegantly.

## Authorization & API Security
All backend interaction routes via the custom `apiClient` abstraction which acts as the unified middleware:
1. Automatically injects the JWT `Bearer` token header.
2. Intercepts `401 Unauthorized` responses to purge the Pinia state, wipe storage, and emit a router redirect to `/login`.
3. Maps standard REST error outputs into typed TypeScript exceptions for the UI to gracefully handle.
