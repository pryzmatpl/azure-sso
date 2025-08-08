# Azure SSO Authentication Gateway

A secure Single Sign-On (SSO) authentication gateway using Microsoft Azure Active Directory (Entra ID) with React frontend and Golang backend.

## 🚀 Features

- **Azure AD Integration**: OAuth 2.0 Authorization Code Flow with PKCE
- **Secure Authentication**: JWT-based session management with secure cookies
- **Modern UI**: React frontend with Tailwind CSS
- **Production Ready**: Docker Compose setup with health checks
- **Security Best Practices**: CSRF protection, secure headers, token validation

## 📋 Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Azure AD (Entra ID) tenant with app registration

## 🛠️ Setup

### 1. Azure AD Configuration

1. **Register Application in Azure AD**:
   - Go to Azure Portal → Azure Active Directory → App registrations
   - Click "New registration"
   - Name: `Azure SSO Gateway`
   - Supported account types: `Accounts in this organizational directory only`
   - Redirect URI: `http://localhost:8080/callback`

2. **Configure Authentication**:
   - Go to Authentication → Add platform → Web
   - Add redirect URI: `http://localhost:8080/callback`
   - Enable "Access tokens" and "ID tokens"

3. **Create Client Secret**:
   - Go to Certificates & secrets → New client secret
   - Copy the secret value (you'll need this)

4. **API Permissions**:
   - Go to API permissions → Add permission
   - Microsoft Graph → Delegated permissions
   - Add: `User.Read`, `openid`, `profile`, `email`

### 2. Environment Configuration

Create a `.env` file in the root directory:

```bash
# Azure AD Configuration
AZURE_CLIENT_ID=your-azure-client-id
AZURE_CLIENT_SECRET=your-azure-client-secret
AZURE_TENANT_ID=your-azure-tenant-id

# JWT Secret (generate a secure random string)
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
```

### 3. Quick Start

```bash
# Build and run with Docker Compose
make docker-run

# Or manually:
docker-compose up -d
```

The application will be available at:
- **Frontend**: http://localhost:3000
- **Backend**: http://localhost:8080

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   React App     │    │   Go Backend    │    │   Azure AD      │
│   (Port 3000)   │◄──►│   (Port 8080)   │◄──►│   (OAuth 2.0)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### Authentication Flow

1. User clicks "Sign in with Microsoft"
2. Backend redirects to Azure AD with PKCE challenge
3. User authenticates with Azure AD
4. Azure AD redirects back with authorization code
5. Backend exchanges code for tokens using PKCE verifier
6. Backend validates ID token using JWKS
7. Backend issues session JWT and sets secure cookie
8. User is redirected to frontend with valid session

## 🐳 Docker Commands

```bash
# Build images
make docker-build

# Start services
make docker-run

# Stop services
make docker-stop

# Clean up
make docker-clean

# View logs
make logs

# Check status
make status
```

## 🛠️ Development

### Local Development

```bash
# Setup development environment
make dev-setup

# Run backend locally
make run

# Run tests
make test

# Run linting
make lint

# Format code
make format
```

### Hot Reload Development

```bash
# Install air for hot reload
go install github.com/cosmtrek/air@latest

# Run with hot reload
make dev
```

## 📁 Project Structure

```
azursso/
├── main.go                 # Go backend application
├── go.mod                  # Go module dependencies
├── Dockerfile              # Backend Docker image
├── docker-compose.yml      # Multi-service orchestration
├── Makefile               # Build and deployment commands
├── frontend/
│   ├── index.html         # React app entry point
│   ├── app.js            # React components
│   ├── Dockerfile        # Frontend Docker image
│   └── nginx.conf        # Nginx configuration
└── README.md             # This file
```

## 🔒 Security Features

- **PKCE (Proof Key for Code Exchange)**: Prevents authorization code interception
- **Secure Cookies**: HttpOnly, Secure flags for session tokens
- **JWT Validation**: Server-side token validation with expiration checks
- **CORS Protection**: Configured for specific origins
- **Security Headers**: XSS protection, content type sniffing prevention
- **Token Validation**: Azure AD ID token validation using JWKS

## 🧪 Testing

```bash
# Run all tests
make test

# Run security scan
make security-scan

# Check health endpoints
curl http://localhost:8080/health
curl http://localhost:3000/health
```

## 📊 Monitoring

### Health Checks

- Backend: `GET /health`
- Frontend: `GET /health`

### Logs

```bash
# View all logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f backend
docker-compose logs -f frontend
```

## 🚀 Production Deployment

### Environment Variables

For production, ensure you have:

1. **Strong JWT Secret**: Use a cryptographically secure random string
2. **HTTPS**: Configure SSL certificates
3. **Domain Configuration**: Update redirect URIs in Azure AD
4. **Environment Variables**: Set all required variables

### Azure Deployment

1. **Azure App Service**: Deploy backend to App Service
2. **Azure Static Web Apps**: Deploy frontend to Static Web Apps
3. **Azure Container Registry**: Use ACR for container images
4. **Azure Key Vault**: Store secrets securely

### Kubernetes Deployment

```bash
# Build and push images
docker build -t your-registry/azursso-backend .
docker build -t your-registry/azursso-frontend ./frontend

# Apply Kubernetes manifests
kubectl apply -f k8s/
```

## 🔧 Configuration

### Backend Configuration

| Environment Variable | Description | Required |
|---------------------|-------------|----------|
| `AZURE_CLIENT_ID` | Azure AD Application ID | Yes |
| `AZURE_CLIENT_SECRET` | Azure AD Client Secret | Yes |
| `AZURE_TENANT_ID` | Azure AD Tenant ID | Yes |
| `JWT_SECRET` | Secret for signing JWTs | Yes |

### Frontend Configuration

The frontend is configured to communicate with the backend at `http://localhost:8080`. For production, update the `API_BASE_URL` in `frontend/app.js`.

## 🐛 Troubleshooting

### Common Issues

1. **CORS Errors**: Ensure backend CORS is configured for frontend origin
2. **Token Validation Failures**: Check Azure AD app registration and permissions
3. **Redirect URI Mismatch**: Verify redirect URI in Azure AD matches backend
4. **Session Expiry**: Check JWT expiration and cookie settings

### Debug Mode

```bash
# Run with debug logging
GIN_MODE=debug make run

# View detailed logs
docker-compose logs -f backend
```

## 📝 API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/login` | GET | Initiates Azure AD OAuth flow |
| `/callback` | GET | Handles Azure AD redirect |
| `/validate` | POST | Validates session JWT |
| `/logout` | GET | Terminates session |
| `/health` | GET | Health check endpoint |

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and linting
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For issues and questions:

1. Check the troubleshooting section
2. Review Azure AD configuration
3. Check application logs
4. Open an issue on GitHub

---

**Note**: This is a demonstration application. For production use, ensure proper security measures, error handling, and monitoring are in place. 