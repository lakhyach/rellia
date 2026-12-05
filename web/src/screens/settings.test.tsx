import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { Settings } from "./Settings";
import { ToastProvider } from "../components/ui";
import { SettingsProvider } from "../state/settings";

const { registerMutation } = vi.hoisted(() => ({ registerMutation: vi.fn() }));

vi.mock("../auth/AuthProvider", () => ({
  useAuth: () => ({ user: { email: "operator@example.com" } }),
}));

vi.mock("../api/hooks", () => ({
  useHealthz: () => ({
    isLoading: false,
    isError: false,
    data: { status: "ok" },
    refetch: vi.fn(),
  }),
  useReadyz: () => ({
    isLoading: false,
    isError: false,
    data: { status: "unavailable", reason: "relay_lag" },
    refetch: vi.fn(),
  }),
  useMetrics: () => ({
    isLoading: false,
    isError: false,
    data: { rellia_workflows_total: { samples: [] } },
    refetch: vi.fn(),
  }),
  useDefinitions: () => ({
    isLoading: false,
    isError: false,
    data: [
      {
        name: "starter-echo",
        version: 1,
        status: "ACTIVE",
        steps: [{ type: "echo" }],
        created_at: "2026-10-23T00:00:00Z",
      },
    ],
  }),
  useRegisterDefinition: () => ({
    mutate: registerMutation,
    isPending: false,
    isError: false,
    error: null,
    data: undefined,
  }),
}));

function renderSettings() {
  window.localStorage.clear();
  return render(
    <MemoryRouter>
      <SettingsProvider>
        <ToastProvider>
          <Settings />
        </ToastProvider>
      </SettingsProvider>
    </MemoryRouter>,
  );
}

beforeEach(() => registerMutation.mockClear());

describe("Settings — account workspace", () => {
  it("shows the signed-in account and private workspace", () => {
    renderSettings();
    expect(screen.getByText("operator@example.com")).toBeInTheDocument();
    expect(screen.getByText(/definitions, instances, audit history/i)).toBeInTheDocument();
  });

  it("reports a degraded /readyz as a warning, never as healthy", () => {
    renderSettings();
    const row = screen.getByText("Readiness").closest("div");
    expect(row).not.toBeNull();
    expect(row).toHaveTextContent("readyz: unavailable · relay_lag");
    expect(row?.querySelector('[class*="text-st-warn"]')).not.toBeNull();
    expect(row?.querySelector('[class*="text-st-completed"]')).toBeNull();
  });

  it("keeps liveness healthy and counts the metric families", () => {
    renderSettings();
    expect(screen.getByText("Liveness").closest("div")).toHaveTextContent("ok");
    expect(screen.getByText("Metrics").closest("div")).toHaveTextContent(
      "1 families",
    );
  });
});

describe("Settings — workflow definitions", () => {
  it("lists the starter definition", () => {
    renderSettings();
    expect(screen.getByRole("tab", { name: /Registry/ })).toBeInTheDocument();
    expect(screen.getAllByText("starter-echo").length).toBeGreaterThan(0);
  });

  it("registers an account-owned versioned definition", async () => {
    renderSettings();
    await userEvent.click(
      screen.getByRole("tab", { name: /Register a new version/ }),
    );
    const submit = screen.getByRole("button", { name: /Register definition/ });
    expect(submit).toBeDisabled();
    await userEvent.type(screen.getByLabelText("Name"), "fulfillment");
    expect(submit).toBeEnabled();
    await userEvent.click(submit);
    expect(registerMutation).toHaveBeenCalledWith(
      {
        name: "fulfillment",
        version: 1,
        steps: [{ type: "echo", max_attempts: 1 }],
      },
      expect.objectContaining({ onSuccess: expect.any(Function) }),
    );
  });

  it("rejects malformed step documents", async () => {
    renderSettings();
    await userEvent.click(
      screen.getByRole("tab", { name: /Register a new version/ }),
    );
    const steps = screen.getByLabelText("Steps document (JSON array)");
    await userEvent.clear(steps);
    await userEvent.type(steps, "[1]");
    expect(steps).toBeInvalid();
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Must be a non-empty JSON array of objects",
    );
    expect(
      screen.getByRole("button", { name: /Register definition/ }),
    ).toBeDisabled();
  });
});
