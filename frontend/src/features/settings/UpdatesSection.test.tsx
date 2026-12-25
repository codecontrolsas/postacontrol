import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../../bindings/postacontrol/app/mailservice", () => ({
  UpdateState: vi.fn(),
  CheckUpdate: vi.fn(() => Promise.resolve()),
  InstallUpdate: vi.fn(() => Promise.resolve()),
  RestartForUpdate: vi.fn(() => Promise.resolve()),
}));

import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { UpdateState } from "../../../bindings/postacontrol/core/model/models";
import { UpdatesSection } from "./UpdatesSection";

function setup(state: Partial<UpdateState>) {
  vi.mocked(svc.UpdateState).mockResolvedValue({
    status: "idle", current: "0.10.1", platform: "rpm", version: "", notes: "", progress: 0, message: "", checkedAt: "", ...state,
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <UpdatesSection />
    </QueryClientProvider>,
  );
}

describe("UpdatesSection", () => {
  beforeEach(() => vi.clearAllMocks());

  it("muestra la versión y busca a pedido", async () => {
    const user = userEvent.setup();
    setup({ status: "current", checkedAt: "2026-12-25T10:00:00-03:00" });
    expect(await screen.findByText("PostaControl está al día")).toBeInTheDocument();
    expect(screen.getByText("0.10.1")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Buscar actualizaciones" }));
    expect(svc.CheckUpdate).toHaveBeenCalledTimes(1);
  });

  it("con una versión nueva muestra qué trae y la instala", async () => {
    const user = userEvent.setup();
    setup({ status: "available", version: "0.11.0", notes: "## Novedades\n- **Rápido:** vuela.\n## Instalación\nsudo dnf" });
    expect(await screen.findByText("Rápido: vuela.")).toBeInTheDocument();
    expect(screen.queryByText(/sudo dnf/)).toBeNull();
    await user.click(screen.getByRole("button", { name: "Actualizar ahora" }));
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(1);
  });

  it("si falla la búsqueda, muestra el motivo y deja buscar de nuevo", async () => {
    setup({ status: "error", message: "No pudimos conectarnos." });
    expect(await screen.findByText("No pudimos conectarnos.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Buscar actualizaciones" })).toBeEnabled();
  });

  it("una copia sin paquete muestra la versión y no ofrece actualizar", async () => {
    setup({ platform: "" });
    expect(await screen.findByText(/no se instaló con un paquete/)).toBeInTheDocument();
    expect(screen.getByText("0.10.1")).toBeInTheDocument();
    expect(screen.queryByRole("button")).toBeNull();
  });
});
