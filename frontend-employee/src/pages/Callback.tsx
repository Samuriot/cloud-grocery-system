import { useEffect } from "react";
import { useNavigate, useLocation } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";

function parseHash(hash: string) {
  const trimmed = hash.startsWith("#") ? hash.slice(1) : hash;
  const params = new URLSearchParams(trimmed);
  return {
    accessToken: params.get("access_token"),
    idToken: params.get("id_token"),
    expiresIn: params.get("expires_in"),
  };
}

export default function Callback() {
  const { setTokens } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  useEffect(() => {
    const { accessToken, idToken, expiresIn } = parseHash(location.hash);
    if (accessToken && expiresIn) {
      const expiresAt = Math.floor(Date.now() / 1000) + Number(expiresIn);
      setTokens({ accessToken, idToken, expiresAt });
      navigate("/", { replace: true });
    } else {
      navigate("/login", { replace: true });
    }
  }, [location.hash, navigate, setTokens]);

  return (
    <div className="page">
      <div className="card">
        <p>Completing sign-in…</p>
      </div>
    </div>
  );
}
