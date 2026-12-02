import { useState } from "react";
import { Link } from "react-router";
import {
  Activity,
  ArrowDownRight,
  ArrowRight,
  Check,
  CircleAlert,
  Clock3,
  Database,
  Fingerprint,
  GitBranch,
  Inbox,
  Play,
  RotateCcw,
  ShieldCheck,
} from "lucide-react";

import { Button } from "@/components/ui/button";

type ScenarioId = "success" | "retry" | "recovery";

interface Scenario {
  id: ScenarioId;
  label: string;
  title: string;
  businessKey: string;
  state: string;
  tone: "completed" | "warn" | "manual";
  summary: string;
  duration: string;
  steps: { name: string; state: string; attempts: string; tone: string }[];
  events: { time: string; title: string; detail: string; tone: string }[];
}

const SCENARIOS: Scenario[] = [
  {
    id: "success",
    label: "Successful run",
    title: "A reservation completes",
    businessKey: "booking-demo-2048",
    state: "COMPLETED",
    tone: "completed",
    summary: "Three ordered steps finish and the terminal state is recorded durably.",
    duration: "2.4 s",
    steps: [
      { name: "reserve_room", state: "COMPLETED", attempts: "1 attempt", tone: "text-st-completed" },
      { name: "authorize_payment", state: "COMPLETED", attempts: "1 attempt", tone: "text-st-completed" },
      { name: "confirm_booking", state: "COMPLETED", attempts: "1 attempt", tone: "text-st-completed" },
    ],
    events: [
      { time: "00.000", title: "Workflow accepted", detail: "Idempotency key recorded; workflow queued.", tone: "bg-st-pending" },
      { time: "00.184", title: "Room reserved", detail: "Step 1 completed; state transition committed.", tone: "bg-st-completed" },
      { time: "01.102", title: "Payment authorized", detail: "Step 2 completed; next step made runnable.", tone: "bg-st-completed" },
      { time: "02.406", title: "Booking confirmed", detail: "Final step completed; workflow is terminal.", tone: "bg-st-completed" },
    ],
  },
  {
    id: "retry",
    label: "Retry & recover",
    title: "A transient failure recovers",
    businessKey: "booking-demo-2051",
    state: "COMPLETED",
    tone: "completed",
    summary: "A failed attempt is recorded, delayed, and retried before the workflow continues.",
    duration: "8.7 s",
    steps: [
      { name: "reserve_room", state: "COMPLETED", attempts: "1 attempt", tone: "text-st-completed" },
      { name: "authorize_payment", state: "COMPLETED", attempts: "2 attempts", tone: "text-st-completed" },
      { name: "confirm_booking", state: "COMPLETED", attempts: "1 attempt", tone: "text-st-completed" },
    ],
    events: [
      { time: "00.000", title: "Workflow accepted", detail: "Placement committed with a stable idempotency key.", tone: "bg-st-pending" },
      { time: "00.212", title: "Room reserved", detail: "Step 1 completed; execution moved forward.", tone: "bg-st-completed" },
      { time: "01.076", title: "Payment attempt failed", detail: "Temporary provider error recorded; retry scheduled.", tone: "bg-st-warn" },
      { time: "04.083", title: "Payment authorized on retry", detail: "Attempt 2 succeeded; prior attempt remains in the ledger.", tone: "bg-st-completed" },
      { time: "08.701", title: "Booking confirmed", detail: "Workflow reached its terminal state.", tone: "bg-st-completed" },
    ],
  },
  {
    id: "recovery",
    label: "Manual recovery",
    title: "An operator resolves a dead letter",
    businessKey: "booking-demo-2057",
    state: "FAILED_MANUAL",
    tone: "manual",
    summary: "Repeated failure is surfaced for a human decision, with the action and reason audited.",
    duration: "3 attempts",
    steps: [
      { name: "reserve_room", state: "COMPLETED", attempts: "1 attempt", tone: "text-st-completed" },
      { name: "authorize_payment", state: "FAILED_MANUAL", attempts: "3 attempts", tone: "text-st-manual" },
      { name: "release_room", state: "COMPENSATED", attempts: "1 attempt", tone: "text-st-compensating" },
    ],
    events: [
      { time: "00.000", title: "Workflow accepted", detail: "Placement and deadline persisted.", tone: "bg-st-pending" },
      { time: "00.201", title: "Room reserved", detail: "Completed step has a registered compensator.", tone: "bg-st-completed" },
      { time: "06.914", title: "Payment exhausted retries", detail: "Failure and dead-letter record persisted for review.", tone: "bg-st-negative" },
      { time: "07.310", title: "Room reservation compensated", detail: "Earlier side effect was safely unwound.", tone: "bg-st-compensating" },
      { time: "—", title: "Waiting for operator", detail: "Resolution requires an authorized action and reason.", tone: "bg-st-manual" },
    ],
  },
];

const CAPABILITIES = [
  { Icon: Database, title: "Durable workflow ledger", copy: "PostgreSQL-backed state, versioned transitions, and an audit trail." },
  { Icon: RotateCcw, title: "Retries with history", copy: "Attempts and retry decisions stay visible instead of disappearing." },
  { Icon: ShieldCheck, title: "Idempotent placement", copy: "Repeated requests with the same key do not create duplicate workflows." },
  { Icon: GitBranch, title: "Compensation & recovery", copy: "Undo completed work in order and surface cases that need an operator." },
  { Icon: Inbox, title: "Dead-letter operations", copy: "Inspect stranded work, preview a resolution, then record the reason." },
  { Icon: Activity, title: "Operational visibility", copy: "Readiness, leases, outbox backlog, metrics, and execution timelines." },
];

export function Demo() {
  const [scenarioId, setScenarioId] = useState<ScenarioId>("retry");
  const [visibleEvents, setVisibleEvents] = useState(2);
  const scenario = SCENARIOS.find((item) => item.id === scenarioId)!;
  const complete = visibleEvents >= scenario.events.length;

  const choose = (id: ScenarioId) => {
    setScenarioId(id);
    setVisibleEvents(1);
  };

  return (
    <div className="mx-auto max-w-[1440px] space-y-6 pb-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="inline-flex items-center gap-2 rounded-full border border-st-warn/25 bg-st-warn/8 px-3 py-1.5 text-xs font-medium text-st-warn">
          <Play className="size-3.5" aria-hidden="true" />
          PUBLIC WALKTHROUGH · SIMULATED DATA
        </div>
        <a
          href="https://github.com/lakhyach/fathom"
          target="_blank"
          rel="noreferrer"
          className="inline-flex items-center gap-1.5 text-xs text-muted-foreground transition-colors hover:text-foreground"
        >
          Explore the source <ArrowRight className="size-3.5" aria-hidden="true" />
        </a>
      </div>

      <section className="grid gap-5 xl:grid-cols-[minmax(0,1.15fr)_minmax(300px,0.85fr)] xl:items-end">
        <div className="space-y-4">
          <p className="font-mono text-[11px] uppercase tracking-[0.2em] text-primary">Durable workflows · visible recovery</p>
          <h1 className="max-w-3xl text-3xl font-semibold tracking-tight text-foreground sm:text-4xl lg:text-[42px] lg:leading-[1.12]">
            When work gets messy, see exactly what happened.
          </h1>
          <p className="max-w-2xl text-sm leading-6 text-muted-foreground sm:text-base">
            Rellia coordinates multi-step workflows with durable state, retries, compensation, and an operator ledger. Explore a labeled example before connecting to a real workspace.
          </p>
        </div>
        <div className="surface-card grid grid-cols-3 divide-x divide-border/60 rounded-2xl px-2 py-4 sm:px-4">
          {[
            ["STATE", "Durable"],
            ["EXECUTION", "Recoverable"],
            ["HISTORY", "Auditable"],
          ].map(([label, value]) => (
            <div key={label} className="px-2 text-center sm:px-3">
              <p className="font-mono text-[9px] tracking-widest text-muted-foreground sm:text-[10px]">{label}</p>
              <p className="mt-1 text-xs font-semibold text-foreground sm:text-sm">{value}</p>
            </div>
          ))}
        </div>
      </section>

      <section aria-labelledby="walkthrough-title" className="surface-card overflow-hidden rounded-2xl">
        <div className="flex flex-wrap items-start justify-between gap-3 border-b border-border/60 px-5 py-4 sm:px-6">
          <div>
            <div className="flex items-center gap-2 text-xs text-primary">
              <Fingerprint className="size-4" aria-hidden="true" />
              <span className="font-mono uppercase tracking-wider">Illustrative execution</span>
            </div>
            <h2 id="walkthrough-title" className="mt-1 text-lg font-semibold tracking-tight">Explore a workflow story</h2>
          </div>
          <span className="rounded-full border border-st-warn/25 bg-st-warn/8 px-2.5 py-1 font-mono text-[10px] text-st-warn">NOT LIVE ENGINE DATA</span>
        </div>

        <div className="grid lg:grid-cols-[240px_minmax(0,1fr)]">
          <nav aria-label="Example scenarios" className="flex gap-2 overflow-x-auto border-b border-border/60 p-4 lg:flex-col lg:border-r lg:border-b-0">
            {SCENARIOS.map((item) => {
              const selected = item.id === scenario.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => choose(item.id)}
                  aria-pressed={selected}
                  className={`min-w-[170px] rounded-xl border px-3 py-3 text-left transition-colors lg:min-w-0 ${selected ? "border-primary/35 bg-primary/8" : "border-border/60 bg-canvas/40 hover:bg-accent/60"}`}
                >
                  <span className="block text-xs font-semibold text-foreground">{item.label}</span>
                  <span className="mt-1 block text-[11px] leading-4 text-muted-foreground">{item.title}</span>
                </button>
              );
            })}
            <div className="hidden rounded-xl bg-canvas/50 p-3 text-[11px] leading-5 text-muted-foreground lg:block">
              <span className="flex items-center gap-2 font-medium text-foreground"><ShieldCheck className="size-3.5 text-primary" /> Safe to explore</span>
              This walkthrough is isolated in the browser. It never reads or writes your live workspace.
            </div>
          </nav>

          <div className="min-w-0 p-4 sm:p-6">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <p className="font-mono text-[11px] text-muted-foreground">{scenario.businessKey}</p>
                <h3 className="mt-1 text-xl font-semibold tracking-tight">{scenario.title}</h3>
                <p className="mt-1 max-w-2xl text-xs leading-5 text-muted-foreground">{scenario.summary}</p>
              </div>
              <span className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 font-mono text-[10px] font-medium ${scenario.tone === "completed" ? "border-st-completed/25 bg-st-completed/8 text-st-completed" : "border-st-manual/25 bg-st-manual/8 text-st-manual"}`}>
                <span className={`size-1.5 rounded-full ${scenario.tone === "completed" ? "bg-st-completed" : "bg-st-manual"}`} />
                {scenario.state}
              </span>
            </div>

            <div className="mt-5 grid gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(260px,0.82fr)]">
              <div className="rounded-xl border border-border/60 bg-canvas/45 p-4">
                <div className="flex items-center justify-between gap-2">
                  <h4 className="text-xs font-semibold">Step execution</h4>
                  <span className="inline-flex items-center gap-1 font-mono text-[10px] text-muted-foreground"><Clock3 className="size-3" />{scenario.duration}</span>
                </div>
                <ol className="mt-4 space-y-3">
                  {scenario.steps.map((step, index) => (
                    <li key={step.name} className="flex items-center gap-3">
                      <span className={`grid size-7 shrink-0 place-items-center rounded-full border border-border/70 bg-card font-mono text-[10px] ${step.tone}`}>
                        {step.state === "COMPLETED" ? <Check className="size-3.5" /> : index + 1}
                      </span>
                      <span className="min-w-0 flex-1">
                        <span className="block truncate font-mono text-[11px] text-foreground">{step.name}</span>
                        <span className="mt-0.5 block text-[10px] text-muted-foreground">{step.attempts}</span>
                      </span>
                      <span className={`font-mono text-[9px] ${step.tone}`}>{step.state}</span>
                    </li>
                  ))}
                </ol>
              </div>

              <div className="rounded-xl border border-border/60 bg-canvas/45 p-4">
                <div className="flex items-center justify-between gap-2">
                  <h4 className="text-xs font-semibold">Decision ledger</h4>
                  <span className="font-mono text-[10px] text-muted-foreground">{visibleEvents}/{scenario.events.length} events</span>
                </div>
                <ol className="mt-4 space-y-0" aria-live="polite">
                  {scenario.events.slice(0, visibleEvents).map((event, index) => (
                    <li key={`${event.time}-${event.title}`} className="relative flex gap-3 pb-4 last:pb-0">
                      {index < visibleEvents - 1 && <span className="absolute top-3 left-[5px] h-full w-px bg-border/80" aria-hidden="true" />}
                      <span className={`relative z-10 mt-1 size-2.5 shrink-0 rounded-full ring-4 ring-card ${event.tone}`} />
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
                          <span className="text-[11px] font-medium text-foreground">{event.title}</span>
                          <span className="font-mono text-[9px] text-muted-foreground">{event.time}</span>
                        </div>
                        <p className="mt-0.5 text-[10px] leading-4 text-muted-foreground">{event.detail}</p>
                      </div>
                    </li>
                  ))}
                </ol>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  className="mt-4 h-8 w-full gap-2 text-[11px]"
                  disabled={complete}
                  onClick={() => setVisibleEvents((count) => Math.min(count + 1, scenario.events.length))}
                >
                  {complete ? <Check className="size-3.5" /> : <ArrowDownRight className="size-3.5" />}
                  {complete ? "Walkthrough complete" : "Reveal next recorded event"}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section aria-labelledby="capabilities-title" className="space-y-3">
        <div className="flex flex-wrap items-end justify-between gap-2">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-[0.18em] text-muted-foreground">Built for the failure path</p>
            <h2 id="capabilities-title" className="mt-1 text-lg font-semibold tracking-tight">What Rellia gives operators</h2>
          </div>
          <span className="inline-flex items-center gap-1.5 text-[10px] text-muted-foreground"><CircleAlert className="size-3.5" /> Examples above are illustrative, not production records</span>
        </div>
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {CAPABILITIES.map(({ Icon, title, copy }) => (
            <article key={title} className="surface-card rounded-xl p-4">
              <Icon className="size-4 text-primary" aria-hidden="true" />
              <h3 className="mt-3 text-sm font-semibold">{title}</h3>
              <p className="mt-1 text-xs leading-5 text-muted-foreground">{copy}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="surface-lit flex flex-col gap-4 rounded-2xl p-5 sm:flex-row sm:items-center sm:justify-between sm:px-6">
        <div>
          <div className="flex items-center gap-2 text-primary"><Fingerprint className="size-4" /><span className="font-mono text-[10px] uppercase tracking-wider">Ready for your own environment</span></div>
          <h2 className="mt-1 text-base font-semibold">Bring an operator API key to inspect a live workspace.</h2>
          <p className="mt-1 text-xs text-muted-foreground">This public walkthrough uses synthetic examples. It does not grant access to the shared operator database.</p>
        </div>
        <Button asChild className="shrink-0 gap-2">
          <Link to="/settings">Open connection settings <ArrowRight className="size-4" /></Link>
        </Button>
      </section>
    </div>
  );
}
