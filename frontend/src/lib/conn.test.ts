import { describe, expect, it } from "vitest";
import type { Account, ConnStatus } from "../../bindings/postacontrol/core/model/models";
import { connDetail, connSummary } from "./conn";

const acc = (id: number, displayName: string) => ({ id, displayName, email: `${id}@b.c` }) as Account;
const st = (accountId: number, state: string, extra: Partial<ConnStatus> = {}) =>
  ({ accountId, state, latencyMs: 0, lastOk: null, ...extra }) as ConnStatus;
const accounts = [acc(1, "Personal"), acc(2, "Hostinger"), acc(3, "")];

describe("connSummary", () => {
  const label = (...states: string[]) =>
    connSummary(accounts.slice(0, states.length), states.map((s, i) => st(i + 1, s)))?.label;

  it("sin cuentas o sin datos no dice nada", () => {
    expect(connSummary([], [])).toBeNull();
    expect(connSummary(accounts, [])).toBeNull();
  });

  it("resume lo más grave", () => {
    expect(label("online", "online")).toBe("Conectado");
    expect(label("online", "connecting")).toBe("Conectando…");
    expect(label("online", "slow", "connecting")).toBe("Conexión lenta");
    expect(label("slow", "auth")).toBe("Contraseña rechazada");
    expect(label("auth", "auth", "online")).toBe("Contraseña rechazada");
    expect(label("online", "offline", "auth")).toBe("Hostinger no responde");
    expect(label("online", "offline", "offline")).toBe("2 cuentas no responden");
    expect(label("offline", "offline")).toBe("Sin conexión");
  });

  it("sin nombre usa el correo", () => {
    expect(connSummary(accounts, [st(1, "online"), st(2, "online"), st(3, "offline")])?.label).toBe("3@b.c no responde");
  });
});

describe("connDetail", () => {
  it("muestra la demora cuando se midió", () => {
    expect(connDetail(st(1, "online", { latencyMs: 120 }))).toBe("Conectada · 120 ms");
    expect(connDetail(st(1, "slow", { latencyMs: 2340 }))).toBe("Lenta · 2,3 s");
    expect(connDetail(st(1, "online"))).toBe("Conectada");
  });

  it("sin conexión dice cuándo anduvo por última vez", () => {
    const now = new Date(2026, 11, 17, 12, 0);
    const lastOk = new Date(2026, 11, 17, 10, 42).toISOString();
    expect(connDetail(st(1, "offline", { lastOk }), now)).toBe("No responde · última conexión: 10:42");
    expect(connDetail(st(1, "offline"), now)).toBe("No responde");
  });
});
