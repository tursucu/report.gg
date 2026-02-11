"use client";

import Link from "next/link";
import { useState } from "react";
import { gql, useMutation } from "@apollo/client";
import { useRouter } from "next/navigation";

const LOGIN_MUTATION = gql`
  mutation Login($email: String!, $password: String!) {
    login(email: $email, password: $password) {
      token
      user {
        email
      }
    }
  }
`;

export default function LoginPage() {
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [login, { loading, error }] = useMutation(LOGIN_MUTATION);
    const router = useRouter();

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            const { data } = await login({ variables: { email, password } });
            if (data?.login?.token) {
                // Store token (in real app, use HTTP-only cookie or secure storage)
                localStorage.setItem("token", data.login.token);
                // alert("Login Successful! (Token stored)"); // Removed alert for smooth DX
                router.push("/dashboard");
            }
        } catch (err) {
            console.error(err);
        }
    };

    return (
        <div className="flex min-h-screen">
            {/* Left: Form */}
            <div className="w-full lg:w-1/2 flex flex-col justify-center px-12 lg:px-24 bg-background">
                <div className="mb-8">
                    <Link href="/" className="text-xl font-bold tracking-tighter">REPORT.GG</Link>
                </div>

                <h1 className="text-3xl font-bold mb-2">Welcome back</h1>
                <p className="text-muted mb-8">Please enter your details to sign in.</p>

                <form onSubmit={handleSubmit} className="space-y-4 max-w-sm">
                    <div>
                        <label className="block text-sm font-medium mb-1">Email</label>
                        <input
                            type="email"
                            value={email}
                            onChange={(e) => setEmail(e.target.value)}
                            className="w-full px-4 py-3 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-black/5"
                            placeholder="Enter your email"
                            required
                        />
                    </div>
                    <div>
                        <label className="block text-sm font-medium mb-1">Password</label>
                        <input
                            type="password"
                            value={password}
                            onChange={(e) => setPassword(e.target.value)}
                            className="w-full px-4 py-3 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-black/5"
                            placeholder="••••••••"
                            required
                        />
                    </div>

                    {error && <div className="text-red-500 text-sm">{error.message}</div>}

                    <button
                        type="submit"
                        disabled={loading}
                        className="w-full py-3 bg-foreground text-background font-medium rounded-lg hover:bg-zinc-800 transition-colors disabled:opacity-50"
                    >
                        {loading ? "Signing in..." : "Sign in"}
                    </button>
                </form>

                <div className="my-8 flex items-center gap-4 max-w-sm">
                    <div className="h-px bg-border flex-1"></div>
                    <span className="text-xs text-muted">OR CONTINUE WITH</span>
                    <div className="h-px bg-border flex-1"></div>
                </div>

                <div className="flex gap-4 max-w-sm">
                    <button className="flex-1 py-2 border border-border rounded-lg hover:bg-subtle transition-colors flex justify-center items-center gap-2">
                        {/* Google Icon Stub */}
                        <div className="w-4 h-4 bg-zinc-400 rounded-full"></div>
                        <span className="text-sm font-medium">Google</span>
                    </button>
                    <button className="flex-1 py-2 border border-border rounded-lg hover:bg-subtle transition-colors flex justify-center items-center gap-2">
                        {/* Discord Icon Stub */}
                        <div className="w-4 h-4 bg-zinc-400 rounded-full"></div>
                        <span className="text-sm font-medium">Discord</span>
                    </button>
                </div>

                <p className="mt-8 text-center text-sm text-muted max-w-sm">
                    Don't have an account? <Link href="/register" className="text-foreground font-medium underline">Sign up</Link>
                </p>
            </div>

            {/* Right: Abstract Visual */}
            <div className="hidden lg:block w-1/2 bg-zinc-50 relative overflow-hidden">
                <div className="absolute inset-0 flex items-center justify-center">
                    <div className="w-96 h-96 bg-zinc-200 rounded-full blur-3xl opacity-50 animate-pulse"></div>
                </div>
            </div>
        </div>
    );
}
