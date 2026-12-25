import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../../../bindings/postacontrol/app/mailservice", () => ({
  UpdateState: vi.fn(),
  InstallUpdate: vi.fn(() => Promise.resolve()),
  RestartForUpdate: vi.fn(() => Promise.resolve()),
}));

import { Toaster, toast } from "sonner";
import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { UpdateState } from "../../../bindings/postacontrol/core/model/models";
import { onSettingsRequest } from "@/lib/events";
import { UPDATE_KEY } from "@/lib/update";
import { UpdateToast } from "./UpdateToast";

const base: UpdateState = {
  status: "available", current: "0.10.1", platform: "rpm", version: "0.11.0", notes: "", progress: 0, message: "", checkedAt: "",
};

function setup(state: Partial<UpdateState>) {
  const qc = new QueryClient();
  vi.mocked(svc.UpdateState).mockResolvedValue({ ...base, ...state });
  render(
    <QueryClientProvider client={qc}>
      <UpdateToast />
      <Toaster />
    </QueryClientProvider>,
  );
  return (next: Partial<UpdateState>) => act(() => qc.setQueryData(UPDATE_KEY, { ...base, ...next }));
}

describe("UpdateToast", () => {
  beforeEach(() => {
    toast.dismiss();
    vi.clearAllMocks();
  });

  it("ofrece actualizar y muestra el avance", async () => {
    const user = userEvent.setup();
    const set = setup({});
    await user.click(await screen.findByRole("button", { name: "Actualizar ahora" }));
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(1);
    set({ status: "downloading", progress: 40 });
    expect(await screen.findByText("Descargando 0.11.0… 40%")).toBeInTheDocument();
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "40");
    expect(screen.queryByRole("button", { name: "Más tarde" })).toBeNull();
    set({ status: "installing" });
    expect(await screen.findByText("El sistema te va a pedir la contraseña.")).toBeInTheDocument();
  });

  it("«Qué trae» abre Configuración en Actualizaciones", async () => {
    const user = userEvent.setup();
    const cb = vi.fn();
    const off = onSettingsRequest(cb);
    setup({});
    await user.click(await screen.findByRole("button", { name: "Qué trae" }));
    expect(cb).toHaveBeenCalledWith("updates");
    off();
  });

  it("«Más tarde» lo esconde, y un error posterior lo vuelve a mostrar", async () => {
    const user = userEvent.setup();
    const set = setup({});
    await user.click(await screen.findByRole("button", { name: "Más tarde" }));
    await waitFor(() => expect(screen.queryByText("Hay una nueva actualización")).toBeNull());
    set({ status: "error", message: "Se cortó la descarga." });
    expect(await screen.findByText("Se cortó la descarga.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Reintentar" }));
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(1);
  });

  it("si un borrador frena el reinicio, deja reiniciar", async () => {
    const user = userEvent.setup();
    setup({ status: "ready", message: "Hay un borrador que no se pudo guardar." });
    expect(await screen.findByText("Hay un borrador que no se pudo guardar.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Reiniciar" }));
    expect(svc.RestartForUpdate).toHaveBeenCalledTimes(1);
  });

  it.each([
    ["una búsqueda fallida", { status: "error", version: "", message: "Sin conexión" }],
    ["la app al día", { status: "current", version: "" }],
  ])("no avisa con %s", async (_n, state) => {
    setup(state);
    await waitFor(() => expect(svc.UpdateState).toHaveBeenCalled());
    await act(() => new Promise((r) => setTimeout(r, 30)));
    expect(screen.queryByRole("status")).toBeNull();
  });
});
