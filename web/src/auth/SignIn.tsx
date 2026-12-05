import { useState, type FormEvent, type ReactNode } from "react";
import {
  ArrowDownRight,
  ArrowRight,
  Check,
  Eye,
  EyeOff,
  Fingerprint,
  KeyRound,
  LockKeyhole,
  Mail,
  ShieldCheck,
  Workflow,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { RelliaMark } from "@/components/brand";
import { authMessage, useAuth } from "./AuthProvider";

export function SignIn() {
  const auth = useAuth();
  const [createAccount, setCreateAccount] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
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
          ? "Your Rellia account is ready. Opening your workspace…"
          : "Check your inbox for a confirmation link. Then sign in to open your workspace.");
      } else {
        await auth.signIn(email.trim(), password);
      }
    } catch (err) {
      setError(authMessage(err));
    } finally {
      setBusy(false);
    }
  }

  function toggleMode() {
    setCreateAccount((current) => !current);
    setShowPassword(false);
    setError("");
    setMessage("");
  }

  return (
    <main
      className="relative isolate grid min-h-[100svh] place-items-center overflow-hidden bg-canvas px-3 py-3 text-foreground sm:px-6 sm:py-6"
      style={{ backgroundImage: "var(--atmosphere-field)" }}
    >
      <div aria-hidden="true" className="pointer-events-none absolute -left-40 top-1/4 size-[28rem] rounded-full bg-primary/10 blur-[120px]" />
      <div aria-hidden="true" className="pointer-events-none absolute -right-40 bottom-0 size-[30rem] rounded-full bg-lime-bright/10 blur-[130px]" />

      <div className="relative grid min-h-[calc(100svh-1.5rem)] w-full max-w-[1380px] overflow-hidden rounded-[26px] border border-border/90 bg-card/90 shadow-[var(--shadow-frame)] backdrop-blur-xl sm:min-h-[calc(100svh-3rem)] sm:rounded-[32px] lg:grid-cols-[minmax(0,1.08fr)_minmax(420px,0.92fr)]">
        <section className="relative hidden flex-col justify-between overflow-hidden border-r border-border bg-canvas/35 p-8 xl:p-10 lg:flex">
          <div aria-hidden="true" className="pointer-events-none absolute -right-20 top-24 size-80 rounded-full border border-primary/10" />
          <div aria-hidden="true" className="pointer-events-none absolute -right-8 top-36 size-56 rounded-full border border-primary/10" />

          <div className="relative z-10 flex items-center justify-between gap-6">
            <BrandLockup />
            <span className="inline-flex items-center gap-2 rounded-full border border-border bg-canvas/70 px-3 py-1.5 font-mono text-[10px] uppercase tracking-[0.16em] text-muted-foreground">
              <span className="size-1.5 rounded-full bg-st-completed shadow-[0_0_12px_var(--st-completed)]" />
              Operator access
            </span>
          </div>

          <div className="relative z-10 my-auto max-w-[680px] py-5 xl:py-6">
            <p className="mb-4 flex items-center gap-2 font-mono text-[11px] font-medium uppercase tracking-[0.24em] text-primary">
              <Workflow className="size-4" aria-hidden="true" />
              Durable workflow orchestration
            </p>
            <h2 className="max-w-[620px] text-[44px] font-semibold leading-[1.06] tracking-[-0.05em] text-foreground xl:text-[54px]">
              When work gets complex, keep the whole story.
            </h2>
            <p className="mt-4 max-w-[540px] text-[15px] leading-6 text-muted-foreground xl:text-base">
              Rellia gives every workflow a durable record, a clear path to recovery, and an operations view built for the people running it.
            </p>

            <div className="mt-6 max-w-[620px] rounded-2xl border border-border/90 bg-canvas/80 p-4 shadow-[var(--shadow-card)] sm:p-5">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <p className="font-mono text-[10px] uppercase tracking-[0.17em] text-muted-foreground">Execution lifecycle</p>
                  <p className="mt-1 text-sm font-semibold">An illustrative workflow record</p>
                </div>
                <span className="rounded-full border border-primary/20 bg-primary/10 px-2.5 py-1 font-mono text-[10px] text-primary">DURABLE BY DESIGN</span>
              </div>

              <div className="mt-4 grid grid-cols-[1fr_auto_1fr_auto_1fr] items-center gap-2 sm:gap-3" aria-label="Illustrative workflow lifecycle: placed, executing, recovered">
                <LifecycleNode label="Placed" icon={<Check className="size-3.5" />} state="complete" />
                <div aria-hidden="true" className="h-px bg-gradient-to-r from-primary/70 to-primary/25" />
                <LifecycleNode label="Executing" icon={<Workflow className="size-3.5" />} state="active" />
                <div aria-hidden="true" className="h-px bg-border" />
                <LifecycleNode label="Recoverable" icon={<ArrowDownRight className="size-3.5" />} state="idle" />
              </div>

              <div className="mt-4 grid grid-cols-3 gap-2 border-t border-border pt-3 sm:gap-4">
                <Capability label="State" value="Versioned" />
                <Capability label="History" value="Append-only" />
                <Capability label="Delivery" value="Outbox" />
              </div>
            </div>

            <div className="mt-4 grid max-w-[620px] grid-cols-3 gap-2.5">
              <Feature icon={<Fingerprint className="size-4" />} title="Private by account" detail="Verified identity scope" />
              <Feature icon={<Workflow className="size-4" />} title="Built to recover" detail="Leases, retries, replay" />
              <Feature icon={<ShieldCheck className="size-4" />} title="Auditable runs" detail="Events you can inspect" />
            </div>
          </div>

          <p className="relative z-10 font-mono text-[9px] tracking-wide text-muted-foreground/80">
            POSTGRESQL LEDGER <span className="px-1.5 text-primary/70">/</span> GO ENGINE <span className="px-1.5 text-primary/70">/</span> RELIABLE EXECUTION
          </p>
        </section>

        <section className="flex min-w-0 flex-col justify-between px-5 py-6 sm:px-10 sm:py-9 lg:px-10 xl:px-14 xl:py-11">
          <div className="lg:hidden">
            <BrandLockup compact />
          </div>

          <div className="mx-auto flex w-full max-w-[420px] flex-1 flex-col justify-center py-10 sm:py-12 lg:py-8">
            <div className="mb-8">
              <div className="mb-5 grid size-12 place-items-center rounded-2xl border border-primary/20 bg-primary/10 text-primary shadow-[0_10px_35px_-18px_var(--primary)]">
                {createAccount ? <KeyRound className="size-5" aria-hidden="true" /> : <LockKeyhole className="size-5" aria-hidden="true" />}
              </div>
              <p className="mb-2 font-mono text-[10px] font-medium uppercase tracking-[0.22em] text-primary">
                {createAccount ? "Get started" : "Secure workspace access"}
              </p>
              <h1 className="text-3xl font-semibold tracking-[-0.04em] sm:text-[34px]">
                {createAccount ? "Create your account" : "Welcome back"}
              </h1>
              <p className="mt-2 text-sm leading-6 text-muted-foreground">
                {createAccount
                  ? "Set up your Rellia account to start running and inspecting durable workflows."
                  : "Sign in to continue to your workflows, execution history, and recovery tools."}
              </p>
            </div>

            {!auth.configured ? (
              <div className="rounded-2xl border border-st-warn/30 bg-st-warn/8 p-4 text-sm leading-6 text-st-warn" role="alert">
                Account sign-in is not configured for this deployment. Please try again later.
              </div>
            ) : (
              <form className="space-y-5" onSubmit={submit}>
                <div className="space-y-2">
                  <Label htmlFor="account-email" className="text-[13px] font-medium">Email address</Label>
                  <div className="relative">
                    <Mail className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
                    <Input
                      id="account-email"
                      className="h-12 rounded-xl border-border/80 bg-canvas/75 pl-10 text-base placeholder:text-muted-foreground/70 sm:text-sm"
                      type="email"
                      autoComplete="email"
                      autoCapitalize="none"
                      spellCheck={false}
                      placeholder="you@company.com"
                      required
                      value={email}
                      onChange={(event) => setEmail(event.target.value)}
                    />
                  </div>
                </div>

                <div className="space-y-2">
                  <div className="flex items-center justify-between gap-3">
                    <Label htmlFor="account-password" className="text-[13px] font-medium">Password</Label>
                    {createAccount && <span className="text-xs text-muted-foreground">At least 8 characters</span>}
                  </div>
                  <div className="relative">
                    <LockKeyhole className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
                    <Input
                      id="account-password"
                      className="h-12 rounded-xl border-border/80 bg-canvas/75 pl-10 pr-16 text-base placeholder:text-muted-foreground/70 sm:text-sm"
                      type={showPassword ? "text" : "password"}
                      autoComplete={createAccount ? "new-password" : "current-password"}
                      minLength={createAccount ? 8 : undefined}
                      required
                      value={password}
                      onChange={(event) => setPassword(event.target.value)}
                    />
                    <button
                      type="button"
                      className="absolute right-2 top-1/2 inline-flex h-9 -translate-y-1/2 items-center gap-1.5 rounded-lg px-2 text-xs font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      aria-label={showPassword ? "Hide password" : "Show password"}
                      aria-pressed={showPassword}
                      onClick={() => setShowPassword((visible) => !visible)}
                    >
                      {showPassword ? <EyeOff className="size-3.5" aria-hidden="true" /> : <Eye className="size-3.5" aria-hidden="true" />}
                      {showPassword ? "Hide" : "Show"}
                    </button>
                  </div>
                </div>

                {error && <p className="rounded-xl border border-st-negative/30 bg-st-negative/8 px-4 py-3 text-sm leading-5 text-st-negative" role="alert">{error}</p>}
                {message && <p className="rounded-xl border border-primary/25 bg-primary/8 px-4 py-3 text-sm leading-5 text-foreground" role="status">{message}</p>}

                <Button className="h-12 w-full justify-center rounded-xl text-sm font-semibold" type="submit" disabled={busy}>
                  {busy ? "Please wait…" : createAccount ? "Create account" : "Sign in to Rellia"}
                  {!busy && <ArrowRight data-slot="icon" className="ml-1" />}
                </Button>
              </form>
            )}

            {auth.configured && (
              <div className="mt-6 text-center text-sm text-muted-foreground">
                {createAccount ? "Already have an account?" : "New to Rellia?"}{" "}
                <button
                  type="button"
                  className="font-semibold text-primary underline-offset-4 transition-colors hover:text-lime-bright hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  onClick={toggleMode}
                >
                  {createAccount ? "Sign in" : "Create an account"}
                </button>
              </div>
            )}

            <div className="mt-8 flex items-start gap-3 rounded-xl border border-border/70 bg-canvas/45 p-3.5 text-xs leading-5 text-muted-foreground">
              <ShieldCheck className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
              <p>Rellia scopes workflow data to your signed-in account. The included <span className="font-mono text-[11px] text-foreground">starter-echo</span> sample has no external business side effects.</p>
            </div>
          </div>

          <footer className="mx-auto flex w-full max-w-[420px] items-center justify-between gap-3 border-t border-border/70 pt-4 text-xs text-muted-foreground">
            <span>Rellia · Workflow Control Plane</span>
            <a className="inline-flex items-center gap-1.5 rounded-md transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" href="https://github.com/lakhyach/rellia" target="_blank" rel="noreferrer">
              Project details <ArrowRight className="size-3" aria-hidden="true" />
            </a>
          </footer>
        </section>
      </div>
    </main>
  );
}

function BrandLockup({ compact = false }: { compact?: boolean }) {
  return (
    <a href="/" className="inline-flex w-fit items-center gap-3 rounded-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" aria-label="Rellia home">
      <span className="grid size-11 place-items-center rounded-[15px] border border-primary/25 bg-primary/10 shadow-[0_10px_30px_-16px_var(--primary)]">
        <RelliaMark size={26} />
      </span>
      <span>
        <span className="block text-lg font-semibold tracking-[-0.035em]">Rellia</span>
        <span className="block text-[11px] tracking-wide text-muted-foreground">Workflow control plane</span>
      </span>
      {compact && <span className="ml-auto rounded-full border border-border px-2.5 py-1 font-mono text-[9px] uppercase tracking-[0.12em] text-muted-foreground">Secure</span>}
    </a>
  );
}

function LifecycleNode({ label, icon, state }: { label: string; icon: ReactNode; state: "complete" | "active" | "idle" }) {
  const tone = state === "complete"
    ? "border-st-completed/30 bg-st-completed/10 text-st-completed"
    : state === "active"
      ? "border-primary/35 bg-primary/12 text-primary shadow-[0_0_26px_-16px_var(--primary)]"
      : "border-border bg-card text-muted-foreground";

  return (
    <div className="flex min-w-0 flex-col items-center gap-2">
      <span className={`grid size-9 place-items-center rounded-xl border ${tone}`}>{icon}</span>
      <span className="truncate text-center font-mono text-[9px] uppercase tracking-[0.08em] text-muted-foreground sm:text-[10px]">{label}</span>
    </div>
  );
}

function Capability({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0">
      <p className="font-mono text-[9px] uppercase tracking-[0.14em] text-muted-foreground">{label}</p>
      <p className="mt-1 truncate text-xs font-medium text-foreground">{value}</p>
    </div>
  );
}

function Feature({ icon, title, detail }: { icon: ReactNode; title: string; detail: string }) {
  return (
    <div className="min-w-0 rounded-xl border border-border/70 bg-canvas/45 p-3.5">
      <span className="mb-3 grid size-8 place-items-center rounded-lg bg-primary/10 text-primary">{icon}</span>
      <p className="truncate text-xs font-semibold">{title}</p>
      <p className="mt-1 truncate text-[10px] text-muted-foreground">{detail}</p>
    </div>
  );
}
