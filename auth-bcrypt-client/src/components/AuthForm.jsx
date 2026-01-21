import { useState } from "react";

export default function AuthForm({ onSubmit }) {
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");

    const handleSubmit = (e) => {
        e.preventDefault();
        onSubmit({ email, password });
    };

    return (
        <form onSubmit={handleSubmit} className="mt-3">
            <div className="mb-2">
                <input
                    type="email"
                    placeholder="Email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    required
                    className="w-full border rounded border-gray-400 px-2 py-1"
                />
            </div>

            <div className="mb-2">
                <input
                    type="password"
                    placeholder="Password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    required
                    className="w-full border rounded border-gray-400 px-2 py-1"
                />
            </div>

            <button className="rounded cursor-pointer hover:opacity-70 w-full py-1 bg-blue-800 text-white" type="submit">Submit</button>
        </form>
    );
}
