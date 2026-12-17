import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../../bindings/postacontrol/app/mailservice", () => ({
  ConnStatus: vi.fn(() => Promise.resolve([])),
  SyncAccount: vi.fn(() => Promise.resolve()),
}));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { Account } from "../../../bindings/postacontrol/core/model/models";
import { TooltipProvider } from "@/components/ui/tooltip";
import { onPasswordRequest } from "@/lib/events";
import { ConnIndicator } from "./ConnIndicator";

const accounts = [
  { id: 1, displayName: "Personal", email: "p@b.c", color: "#f00" },
  { id: 2, displayName: "Trabajo", email: "t@b.c", color: "#0f0" },
] as Account[];

const states = (...ss: string[]) =>
  vi.mocked(svc.ConnStatus).mockResolvedValue(
    ss.map((state, i) => ({ accountId: i + 1, state, latencyMs: 120, lastOk: null })) as never,
  );

function renderIndicator(compact = false) {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <TooltipProvider>
        <ConnIndicator accounts={accounts} compact={compact} />
      </TooltipProvider>
    </QueryClientProvider>,
  );
}

describe("ConnIndicator", () => {
  beforeEach(() => vi.clearAllMocks());

  it("conectado: muestra el resumen y, al tocarlo, el detalle sin Reintentar", async () => {
    states("online", "online");
    renderIndicator();
    await userEvent.click(await screen.findByRole("button", { name: "Conexión: Conectado" }));
    expect(await screen.findAllByText("Conectada · 120 ms")).toHaveLength(2);
    expect(screen.queryByRole("button", { name: "Reintentar" })).toBeNull();
  });

  it("Reintentar sincroniza solo las cuentas caídas", async () => {
    states("online", "offline");
    renderIndicator();
    await userEvent.click(await screen.findByRole("button", { name: "Conexión: Trabajo no responde" }));
    await userEvent.click(await screen.findByRole("button", { name: "Reintentar" }));
    await waitFor(() => expect(svc.SyncAccount).toHaveBeenCalledTimes(1));
    expect(svc.SyncAccount).toHaveBeenCalledWith(2);
  });

  it("con la contraseña rechazada ofrece cambiarla", async () => {
    states("auth", "online");
    const asked = vi.fn();
    const off = onPasswordRequest(asked);
    renderIndicator();
    await userEvent.click(await screen.findByRole("button", { name: "Conexión: Contraseña rechazada" }));
    await userEvent.click(await screen.findByRole("button", { name: "Cambiar" }));
    expect(asked).toHaveBeenCalledWith(1);
    off();
  });

  it("plegado es un ícono con el mismo nombre", async () => {
    states("offline", "offline");
    renderIndicator(true);
    const b = await screen.findByRole("button", { name: "Conexión: Sin conexión" });
    expect(b.textContent).toBe("");
  });

  it("sin datos del núcleo no aparece", async () => {
    states();
    renderIndicator();
    await waitFor(() => expect(svc.ConnStatus).toHaveBeenCalled());
    expect(screen.queryByRole("button")).toBeNull();
  });
});
