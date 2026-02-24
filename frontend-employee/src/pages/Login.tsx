import { useAuth } from "../auth/AuthContext";

export default function Login() {
  const { login } = useAuth();

  return (
    <div className="page">
      <div className="card">
        <h1>Employee Portal</h1>
        <p>Sign in with your company Cognito account to manage inventory.</p>
        <button onClick={login} className="btn primary">Sign In</button>
      </div>
    </div>
  );
}
