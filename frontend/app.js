const { useState, useEffect } = React;

// API configuration
const API_BASE_URL = 'http://localhost:8080';

// Main App Component
function App() {
    const [user, setUser] = useState(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        checkAuthStatus();
    }, []);

    const checkAuthStatus = async () => {
        try {
            setLoading(true);
            setError(null);
            
            const response = await axios.post(`${API_BASE_URL}/validate`, {}, {
                withCredentials: true
            });
            
            if (response.data.user) {
                setUser(response.data.user);
            }
        } catch (err) {
            console.log('Not authenticated or session expired');
            setUser(null);
        } finally {
            setLoading(false);
        }
    };

    const handleLogin = () => {
        window.location.href = `${API_BASE_URL}/login`;
    };

    const handleLogout = async () => {
        try {
            await axios.get(`${API_BASE_URL}/logout`, {
                withCredentials: true
            });
        } catch (err) {
            console.error('Logout error:', err);
        } finally {
            setUser(null);
            window.location.href = `${API_BASE_URL}/logout`;
        }
    };

    if (loading) {
        return (
            <div className="min-h-screen flex items-center justify-center">
                <div className="text-center">
                    <div className="loading w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full mx-auto mb-4"></div>
                    <p className="text-gray-600">Loading...</p>
                </div>
            </div>
        );
    }

    return (
        <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100">
            <div className="container mx-auto px-4 py-8">
                <header className="text-center mb-8">
                    <h1 className="text-4xl font-bold text-gray-800 mb-2">
                        Azure SSO Gateway
                    </h1>
                    <p className="text-gray-600">
                        Secure Single Sign-On with Microsoft Azure AD
                    </p>
                </header>

                {error && (
                    <div className="max-w-md mx-auto mb-6 bg-red-50 border border-red-200 rounded-lg p-4">
                        <div className="flex">
                            <div className="flex-shrink-0">
                                <svg className="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                                    <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                                </svg>
                            </div>
                            <div className="ml-3">
                                <p className="text-sm text-red-800">{error}</p>
                            </div>
                        </div>
                    </div>
                )}

                <main className="max-w-md mx-auto">
                    {user ? (
                        <AuthenticatedView user={user} onLogout={handleLogout} />
                    ) : (
                        <LoginView onLogin={handleLogin} />
                    )}
                </main>
            </div>
        </div>
    );
}

// Login View Component
function LoginView({ onLogin }) {
    return (
        <div className="bg-white rounded-lg shadow-lg p-8">
            <div className="text-center mb-6">
                <div className="mx-auto w-16 h-16 bg-blue-100 rounded-full flex items-center justify-center mb-4">
                    <svg className="w-8 h-8 text-blue-600" fill="currentColor" viewBox="0 0 20 20">
                        <path fillRule="evenodd" d="M3 3a1 1 0 000 2v8a2 2 0 002 2h2.586l-1.293 1.293a1 1 0 101.414 1.414L10 15.414l2.293 2.293a1 1 0 001.414-1.414L12.414 15H15a2 2 0 002-2V5a1 1 0 100-2H3zm11.707 4.707a1 1 0 00-1.414-1.414L10 9.586 8.707 8.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                    </svg>
                </div>
                <h2 className="text-2xl font-semibold text-gray-800 mb-2">
                    Welcome Back
                </h2>
                <p className="text-gray-600">
                    Sign in with your Microsoft account to continue
                </p>
            </div>

            <button
                onClick={onLogin}
                className="w-full bg-blue-600 hover:bg-blue-700 text-white font-semibold py-3 px-4 rounded-lg transition duration-200 flex items-center justify-center space-x-2"
            >
                <svg className="w-5 h-5" viewBox="0 0 20 20" fill="currentColor">
                    <path fillRule="evenodd" d="M3 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zm0 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zm0 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zm0 4a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1z" clipRule="evenodd" />
                </svg>
                <span>Sign in with Microsoft</span>
            </button>

            <div className="mt-6 text-center">
                <p className="text-sm text-gray-500">
                    This application uses Azure Active Directory for secure authentication
                </p>
            </div>
        </div>
    );
}

// Authenticated View Component
function AuthenticatedView({ user, onLogout }) {
    return (
        <div className="bg-white rounded-lg shadow-lg overflow-hidden">
            {/* Header */}
            <div className="bg-gradient-to-r from-blue-600 to-indigo-600 px-6 py-4">
                <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-3">
                        <div className="w-10 h-10 bg-white bg-opacity-20 rounded-full flex items-center justify-center">
                            <svg className="w-5 h-5 text-white" fill="currentColor" viewBox="0 0 20 20">
                                <path fillRule="evenodd" d="M10 9a3 3 0 100-6 3 3 0 000 6zm-7 9a7 7 0 1114 0H3z" clipRule="evenodd" />
                            </svg>
                        </div>
                        <div>
                            <h2 className="text-white font-semibold">{user.name || 'User'}</h2>
                            <p className="text-blue-100 text-sm">{user.email}</p>
                        </div>
                    </div>
                    <button
                        onClick={onLogout}
                        className="text-white hover:text-blue-100 transition duration-200"
                        title="Sign out"
                    >
                        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
                        </svg>
                    </button>
                </div>
            </div>

            {/* Content */}
            <div className="p-6">
                <HelloWorld user={user} />
                
                <div className="mt-6 pt-6 border-t border-gray-200">
                    <h3 className="text-lg font-semibold text-gray-800 mb-4">Session Information</h3>
                    <div className="space-y-3">
                        <div className="flex justify-between">
                            <span className="text-gray-600">User ID:</span>
                            <span className="font-mono text-sm bg-gray-100 px-2 py-1 rounded">
                                {user.id}
                            </span>
                        </div>
                        <div className="flex justify-between">
                            <span className="text-gray-600">Email:</span>
                            <span className="text-gray-800">{user.email}</span>
                        </div>
                        <div className="flex justify-between">
                            <span className="text-gray-600">Name:</span>
                            <span className="text-gray-800">{user.name}</span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}

// Hello World Component (Protected)
function HelloWorld({ user }) {
    return (
        <div className="text-center">
            <div className="mb-4">
                <div className="mx-auto w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mb-4">
                    <svg className="w-8 h-8 text-green-600" fill="currentColor" viewBox="0 0 20 20">
                        <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                    </svg>
                </div>
            </div>
            
            <h2 className="text-2xl font-bold text-gray-800 mb-2">
                Hello, {user.name || 'World'}! 👋
            </h2>
            
            <p className="text-gray-600 mb-4">
                Welcome to the Azure SSO Gateway. You have successfully authenticated with Microsoft Azure AD.
            </p>
            
            <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
                <p className="text-blue-800 text-sm">
                    <strong>Security Status:</strong> Your session is protected by Azure Active Directory authentication.
                </p>
            </div>
        </div>
    );
}

// Render the app
ReactDOM.render(<App />, document.getElementById('root')); 