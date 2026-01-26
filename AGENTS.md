# EAP Simulator - Agent Development Guide

## Build Commands

### Backend (Go)
```bash
# Navigate to backend directory
cd backend

# Install dependencies
go mod tidy

# Build application
go build -o eap-simulator .

# Run application (auto-opens browser)
go run main.go

# Run with specific port
PORT=9090 go run main.go
```

### Quick Start (Build and Run)
```bash
# Build frontend and backend
./build.sh

# Run the application (production mode)
./run.sh

# Run in dev mode (with hot-reload and debugging)
./run.sh dev
```

### Frontend (Vue.js + TypeScript)
```bash
# Navigate to frontend directory
cd frontend

# Install dependencies
npm install

# Development server (http://localhost:3000)
npm run dev

# Build for production (TypeScript compilation + build)
npm run build

# Preview production build
npm run preview
```

### Testing
```bash
# Run all tests (when available)
cd backend
go test ./...

# Run specific test (when available)
cd backend
go test -run TestFunctionName

# Frontend tests (when available)
cd frontend && npm test
```

### TypeScript Configuration
```json
// tsconfig.json
{
  "compilerOptions": {
    "strict": true,
    "target": "ES2020",
    "module": "ESNext",
    "moduleResolution": "node",
    "lib": ["ES2020", "DOM"],
    "jsx": "preserve",
    "skipLibCheck": true
  }
}
```

## Code Style Guidelines

### Go Backend
- **Import Style**: Use goimports, group imports into standard, third-party, and local
- **Naming**: CamelCase for exported, camelCase for unexported
- **Error Handling**: Always handle errors explicitly, use fmt.Errorf for wrapping
- **Database**: Use prepared statements for SQL queries to prevent injection
- **API**: Follow RESTful conventions, return consistent JSON responses
- **Logging**: Use standard log package, include timestamps and context

### Vue.js + TypeScript Frontend (Composition API)
- **TypeScript**: Use TypeScript for all new code
- **File Extensions**: Use `.ts` and `.vue` extensions
- **Type Definitions**: Centralize types in `src/types/index.ts`
- **Interface Usage**: Define interfaces for API requests/responses, props, and data models
- **Component Structure**: Use `<script setup lang="ts">` syntax for all components
- **Component Naming**: PascalCase for component files and definitions
- **Reactive Data**: Use `ref<T>()` for primitive values, `reactive<T>()` for objects with generic types
- **Props**: Define props with TypeScript interfaces, use camelCase in components, kebab-case in templates
- **Event Handling**: Use descriptive event names, avoid HTML event names
- **Form Elements**: Set appropriate width for Select components (e.g., `style="width: 240px"`) for better UI appearance
- **Imports**: Order: Vue ecosystem, third-party libraries, local components, types
- **Composition Functions**: Extract reusable logic into composables with proper typing
- **Lifecycle Hooks**: Use `onMounted()`, `onUnmounted()`, etc. from Vue
- **Router**: Use `useRouter()` and `useRoute()` for navigation
- **Styling**: Use scoped styles, follow BEM methodology for class names
- **State Management**: Prefer reactive refs with proper typing, avoid direct mutations
- **API Client**: Use typed axios instances with proper error handling
- **Any Type Avoidance**: Avoid using `any`, use proper types or `unknown` where appropriate

### Database Schema
- **Table Naming**: Plural nouns, snake_case
- **Column Naming**: snake_case, descriptive names
- **Constraints**: Always use primary keys, foreign keys where appropriate
- **Indexes**: Add indexes for frequently queried columns
- **Migrations**: Create migration files for schema changes

### API Design
- **Endpoints**: Use kebab-case, resource-oriented URLs
- **HTTP Methods**: GET (retrieve), POST (create), PUT (update), DELETE (remove)
- **Status Codes**: 200 (OK), 201 (Created), 400 (Bad Request), 401 (Unauthorized), 500 (Server Error)
- **Responses**: Consistent JSON structure with message/data fields
- **Validation**: Validate all inputs, return specific error messages

### Project Structure
```
eap_simulator/
├── build.sh            # Build script
├── run.sh              # Run script
├── out/                # Build output directory
│   ├── eap-simulator   # Backend executable
│   └── frontend/
│       └── dist/      # Frontend build output
├── backend/            # Go Backend
│   ├── main.go          # Application entry point
│   ├── config/          # Configuration files
│   ├── handlers/        # HTTP handlers
│   ├── models/          # Data models and structs
│   ├── database/        # Database operations
│   ├── middleware/      # HTTP middleware (auth, CORS, etc.)
│   ├── utils/           # Utility functions
│   ├── repository/      # Data repository layer
│   ├── service/         # Business logic layer
│   ├── migrations/      # Database migrations
│   ├── sml/             # SML-related logic
│   ├── go.mod           # Go module configuration
│   └── go.sum           # Go dependency lock file
└── frontend/           # Vue.js + TypeScript application
    ├── src/
    │   ├── components/  # Vue components (TypeScript)
    │   │   ├── Layout.vue           # Main layout with navigation
    │   │   ├── LoginPage.vue        # Login page
    │   │   ├── SuccessPage.vue      # Success page after login
    │   │   ├── EnginePage.vue       # Engine/Equipment Configuration (TypeScript)
    │   │   ├── RoleManagement.vue   # Role management (TypeScript)
    │   │   ├── AutoReplayPage.vue   # Auto replay configuration
    │   │   ├── SMLPage.vue          # SML editor (TypeScript)
    │   │   └── CommunicationPage.vue # Communication process display
    │   ├── api/         # API clients (TypeScript)
    │   │   ├── equipment.ts  # Equipment API (TypeScript)
    │   │   ├── sml.ts          # SML API (TypeScript)
    │   │   └── user.ts         # User API (TypeScript)
    │   ├── types/       # TypeScript type definitions
    │   ├── utils/       # Frontend utilities (TypeScript)
    │   ├── main.ts      # Application entry point (TypeScript)
    │   ├── env.d.ts     # TypeScript environment declarations
    │   └── App.vue
    ├── public/          # Static assets
    ├── index.html       # Main HTML entry
    ├── dist/            # Build output
    ├── package.json     # Node.js dependencies
    ├── vite.config.ts   # Vite configuration
    └── tsconfig.json    # TypeScript configuration
```

### Security Best Practices
- **Authentication**: Use JWT tokens for API authentication
- **Password Security**: Hash passwords using bcrypt
- **CORS**: Configure appropriate CORS policies
- **Input Validation**: Validate all user inputs on both client and server
- **SQL Injection**: Always use parameterized queries
- **Environment Variables**: Store sensitive data in environment variables

### Development Workflow
1. Create feature branch from main
2. Implement backend API endpoints first
3. Create corresponding frontend components
4. Add tests for new functionality
5. Run linting and type checking
6. Test complete user flow
7. Submit pull request for review

### Configuration
- **Environment**: Use .env files for local development
- **Database**: SQLite for development, configurable for production
- **Ports**: Backend: 8080, Frontend dev: 3000
- **Logging**: Different log levels for development vs production
- **TypeScript**: Enable strict mode in tsconfig.json for better type safety

### Common Patterns
- **Error Responses**: `{"error": "descriptive message"}`
- **Success Responses**: `{"message": "operation successful", "data": {...}}`
- **Pagination**: Use `limit` and `offset` query parameters
- **Filtering**: Use query parameters for data filtering
- **Versioning**: Include API version in URL path (/api/v1/)
- **TypeScript**: Always define proper types for API responses and data models
- **Generics**: Use generic types `ref<T>()` and `reactive<T>()` for type safety

### Performance Considerations
- **Database**: Use connection pooling for high-load scenarios
- **Frontend**: Lazy load routes and components
- **Caching**: Implement appropriate caching strategies
- **Compression**: Enable gzip compression for API responses
- **Static Assets**: Serve static files via CDN in production

### Common Issues and Solutions

#### Static Files 404 Error
If frontend assets return 404 errors:
1. Check that frontend is built: `./build.sh`
2. Verify assets exist in `out/frontend/dist/assets/`
3. Run the application: `./run.sh` from project root
4. Ensure static routes are defined before API routes in Go server

#### Frontend Architecture Note
- Equipment API (frontend/src/api/equipment.ts) is retained for EnginePage.vue usage
- EnginePage.vue provides equipment configuration functionality
- EquipmentManagement component has been removed to avoid duplication

#### Database Issues
- SQLite database file `backend/database/eap.db` is created automatically on first run
- Default admin user (admin/123456) is inserted automatically
- Database schema is in `backend/main.go` initDB() function

#### CORS Configuration
- Backend accepts requests from `http://localhost:3000` for development
- In production, update CORS origins accordingly
- API routes are prefixed with `/api`