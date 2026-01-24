# EAP Simulator - Agent Development Guide

## Build Commands

### Backend (Go)
```bash
# Install dependencies
go mod tidy

# Build application
go build -o eap-simulator .

# Run application (auto-opens browser)
go run main.go

# Run with specific port
PORT=9090 go run main.go
```

### Frontend (Vue.js)
```bash
# Navigate to frontend directory
cd frontend

# Install dependencies
npm install

# Development server (http://localhost:3000)
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview
```

### Testing
```bash
# Run all tests (when available)
go test ./...

# Run specific test (when available)
go test -run TestFunctionName

# Frontend tests (when available)
cd frontend && npm test
```

## Code Style Guidelines

### Go Backend
- **Import Style**: Use goimports, group imports into standard, third-party, and local
- **Naming**: CamelCase for exported, camelCase for unexported
- **Error Handling**: Always handle errors explicitly, use fmt.Errorf for wrapping
- **Database**: Use prepared statements for SQL queries to prevent injection
- **API**: Follow RESTful conventions, return consistent JSON responses
- **Logging**: Use standard log package, include timestamps and context

### Vue.js Frontend (Composition API)
- **Component Structure**: Use `<script setup>` syntax for all components
- **Component Naming**: PascalCase for component files and definitions
- **Reactive Data**: Use `ref()` for primitive values, `reactive()` for objects
- **Props**: Use camelCase in components, kebab-case in templates
- **Event Handling**: Use descriptive event names, avoid HTML event names
- **Imports**: Order: Vue ecosystem, third-party libraries, local components
- **Composition Functions**: Extract reusable logic into composables
- **Lifecycle Hooks**: Use `onMounted()`, `onUnmounted()`, etc. from Vue
- **Router**: Use `useRouter()` and `useRoute()` for navigation
- **Styling**: Use scoped styles, follow BEM methodology for class names
- **State Management**: Prefer reactive refs, avoid direct mutations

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
├── main.go              # Application entry point
├── handlers/            # HTTP handlers
├── models/              # Data models and structs
├── database/            # Database operations and migrations
├── middleware/          # HTTP middleware (auth, CORS, etc.)
├── utils/               # Utility functions
├── frontend/            # Vue.js application
│   ├── src/
│   │   ├── components/  # Vue components
│   │   ├── views/       # Page components
│   │   ├── router/      # Vue Router config
│   │   ├── stores/      # State management
│   │   └── utils/       # Frontend utilities
│   ├── public/          # Static assets
│   └── dist/            # Build output
└── docs/                # Documentation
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

### Common Patterns
- **Error Responses**: `{"error": "descriptive message"}`
- **Success Responses**: `{"message": "operation successful", "data": {...}}`
- **Pagination**: Use `limit` and `offset` query parameters
- **Filtering**: Use query parameters for data filtering
- **Versioning**: Include API version in URL path (/api/v1/)

### Performance Considerations
- **Database**: Use connection pooling for high-load scenarios
- **Frontend**: Lazy load routes and components
- **Caching**: Implement appropriate caching strategies
- **Compression**: Enable gzip compression for API responses
- **Static Assets**: Serve static files via CDN in production

### Common Issues and Solutions

#### Static Files 404 Error
If frontend assets return 404 errors:
1. Check that frontend is built: `cd frontend && npm run build`
2. Verify assets exist in `frontend/dist/assets/`
3. Run `./test-static.sh` to verify configuration
4. Ensure static routes are defined before API routes in Go server

#### Frontend Development
- Frontend dev server runs on port 3000 with proxy to backend
- Production builds serve static files from Go server on port 8080
- Vite config: assets use absolute paths `/assets/` in production

#### Database Issues
- SQLite database file `eap.db` is created automatically on first run
- Default admin user (admin/123456) is inserted automatically
- Database schema is in `main.go` initDB() function

#### CORS Configuration
- Backend accepts requests from `http://localhost:3000` for development
- In production, update CORS origins accordingly
- API routes are prefixed with `/api`