"use client";

import Link from "next/link";
import { useState } from "react";
import { gql, useMutation } from "@apollo/client";
import { useRouter } from "next/navigation";

const REGISTER_MUTATION = gql`
  mutation Register($email: String!, $password: String!) {
    register(email: $email, password: $password) {
      token
      user {
        email
      }
    }
  }
`;

export default function RegisterPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [register, { loading, error }] = useMutation(REGISTER_MUTATION);
  const router = useRouter();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const { data } = await register({ variables: { email, password } });
      if (data?.register?.token) {
        localStorage.setItem("token", data.register.token);
        // alert("Account Created! Redirecting...");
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

        <h1 className="text-3xl font-bold mb-2">Create an account</h1>
        <p className="text-muted mb-8">Start your journey to better performance.</p>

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
              placeholder="Create a password"
              required
            />
          </div>

          {error && <div className="text-red-500 text-sm">{error.message}</div>}

          <button
            type="submit"
            disabled={loading}
            className="w-full py-3 bg-foreground text-background font-medium rounded-lg hover:bg-zinc-800 transition-colors disabled:opacity-50"
          >
            {loading ? "Creating Account..." : "Sign up"}
          </button>
        </form>

        <p className="mt-8 text-center text-sm text-muted max-w-sm">
          Already have an account? <Link href="/login" className="text-foreground font-medium underline">Log in</Link>
        </p>
      </div>

      {/* Right: Abstract Visual */}
      <div className="hidden lg:block w-1/2 bg-zinc-900 relative overflow-hidden">
        <div className="absolute inset-0 flex items-center justify-center">
          {/* Darker visual for contrast with Login page possibly, or same style */}
          <div className="w-96 h-96 bg-zinc-800 rounded-full blur-3xl opacity-50 animate-pulse"></div>
        </div>
      </div>
    </div>
  );
}
