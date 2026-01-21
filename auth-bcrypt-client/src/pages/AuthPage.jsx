import { useState } from "react";
import { login, register } from "../api/auth";
import AuthForm from "../components/AuthForm";

export default function AuthPage() {
    const [result, setResult] = useState(null);

    const handleRegister = async (data) => {
        try {
            const res = await register(data);
            setResult({ success: true, message: res.data.message });
        } catch (err) {
            setResult({
                success: false,
                message: err.response?.data?.message || "Register failed",
            });
        }
    };

    const handleLogin = async (data) => {
        try {
            const res = await login(data);
            setResult({ success: true, message: res.data.message });
        } catch (err) {
            setResult({
                success: false,
                message: err.response?.data?.message || "Login failed",
            });
        }
    };

    return (
        <div className="max-w-sm mt-24">
            <h2 className="text-lg font-medium">Register</h2>
            <AuthForm onSubmit={handleRegister} />

            <hr className="my-6" />

            <h2 className="text-lg font-medium">Login</h2>
            <AuthForm onSubmit={handleLogin} />

            {result && (
                <p className={`mt-3 text-center text-lg ${result.success ? 'text-green-700' : 'text-red-700'}`}>
                    {result.message}
                </p>
            )}
        </div>
    );
}
