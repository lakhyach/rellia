import { useState, type FormEvent } from "react";
import { ArrowRight, Workflow } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { RelliaMark } from "@/components/brand";
import { authMessage, useAuth } from "./AuthProvider";

export function SignIn() {
  const auth = useAuth();
  const [createAccount, setCreateAccount] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    setMessage("");
    try {
      if (createAccount) {
        const signedIn = await auth.signUp(email.trim(), password);
        setMessage(signedIn
          ? "Your Rellia workspace is ready."
          : "Check your email to confirm your account, then sign in to open your workspace.");
      } else {
        await auth.signIn(email.trim(), password);
      }
    } catch (err) {
      setError(authMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="grid min-h-screen place-items-center bg-[#0a0f0b] px-5 py-10 text-foreground">
      <section className="w-full max-w-md rounded-3xl border border-border/80 bg-card p-7 shadow-2xl sm:p-9">
        <div className="mb-8 flex items-center gap-3">
          <div className="grid size-12 place-items-center rounded-2xl border border-primary/40 bg-primary/10">
            <RelliaMark size={26} />
          </div>
          <div>
            <p className="text-lg font-semibold tracking-tight">Rellia</p>
            <p className="text-xs text-muted-foreground">Workflow control plane</p>
          </div>
        </div>

        <div className="mb-7">
          <div className="mb-3 grid size-10 place-items-center rounded-xl bg-chip text-primary">
            <Workflow className="size-5" aria-hidden="true" />
          </div>
          <h1 className="text-2xl font-semibold tracking-tight">
            {createAccount ? "Create your workspace" : "Sign in to Rellia"}
          </h1>
          <p className="mt-2 text-sm leading-6 text-muted-foreground">
            Access your workflows, execution history, recovery tools, and operational metrics.
            Your workspace data is private to your account.
          </p>
        </div>

        {!auth.configured ? (
          <div className="rounded-xl border border-st-warn/40 bg-st-warn/10 p-4 text-sm" role="alert">
            Account sign-in is not configured for this deployment. Please try again later.
          </div>
        ) : (
          <form className="space-y-4" onSubmit={submit}>
            <div className="space-y-1.5">
              <Label htmlFor="account-email">Email</Label>
              <Input id="account-email" type="email" autoComplete="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="account-password">Password</Label>
              <Input id="account-password" type="password" autoComplete={createAccount ? "new-password" : "current-password"} minLength={8} required value={password} onChange={(e) => setPassword(e.target.value)} />
            </div>
            {error && <p className="rounded-lg border border-st-negative/35 bg-st-negative/10 p-3 text-sm text-st-negative" role="alert">{error}</p>}
            {message && <p className="rounded-lg border border-primary/35 bg-primary/10 p-3 text-sm" role="status">{message}</p>}
            <Button className="w-full justify-center" type="submit" disabled={busy}>
              {busy ? "Please wait…" : createAccount ? "Create account" : "Sign in"}
              {!busy && <ArrowRight data-slot="icon" />}
            </Button>
          </form>
        )}

        <p className="mt-6 text-center text-sm text-muted-foreground">
          {createAccount ? "Already have an account?" : "New to Rellia?"}{" "}
          <button
            type="button"
            className="font-medium text-primary underline-offset-4 hover:underline"
            onClick={() => { setCreateAccount((v) => !v); setError(""); setMessage(""); }}
          >
            {createAccount ? "Sign in" : "Create an account"}
          </button>
        </p>
      </section>
    </main>
  );
}
