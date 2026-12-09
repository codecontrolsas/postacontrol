import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("../../../bindings/postacontrol/app/mailservice", () => ({
  OpenExternal: vi.fn(() => Promise.resolve()),
  OpenMailto: vi.fn(() => Promise.resolve()),
}));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

import * as svc from "../../../bindings/postacontrol/app/mailservice";
import { FRAME_SCRIPT_HASH } from "@/lib/frameBridge";
import { SafeHtmlFrame } from "./SafeHtmlFrame";

describe("SafeHtmlFrame", () => {
  // Origen opaco: el correo no comparte origen con la app, y el único script
  // que corre adentro es el puente, habilitado por hash en la CSP.
  it("usa sandbox de origen opaco, sin popups", () => {
    render(<SafeHtmlFrame html="<p>hola</p>" text="" allowRemote={false} accountId={1} />);
    const frame = screen.getByTitle("Contenido del correo") as HTMLIFrameElement;
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts");
    expect(frame.srcdoc).toContain(FRAME_SCRIPT_HASH);
  });

  it("sin HTML muestra el texto plano", () => {
    render(<SafeHtmlFrame html="" text="solo texto" allowRemote={false} accountId={1} />);
    expect(screen.getByText("solo texto")).toBeTruthy();
  });

  it("en texto plano, el clic en un enlace lo abre afuera", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="" text="ir a https://x.com" allowRemote={false} accountId={1} />);
    fireEvent.click(screen.getByRole("link", { name: "https://x.com" }));
    expect(svc.OpenExternal).toHaveBeenCalledWith("https://x.com");
  });

  it("en texto plano, un mailto abre el redactor con la cuenta", () => {
    render(<SafeHtmlFrame html="" text="a ana@x.com" allowRemote={false} accountId={4} />);
    fireEvent.click(screen.getByRole("link", { name: "ana@x.com" }));
    expect(svc.OpenMailto).toHaveBeenCalledWith("mailto:ana@x.com", 4);
  });

  it("en texto plano, el clic del medio abre afuera y no navega", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="" text="ir a https://x.com" allowRemote={false} accountId={1} />);
    const ev = new MouseEvent("auxclick", { bubbles: true, cancelable: true, button: 1 });
    fireEvent(screen.getByRole("link", { name: "https://x.com" }), ev);
    expect(ev.defaultPrevented).toBe(true);
    expect(svc.OpenExternal).toHaveBeenCalledWith("https://x.com");
  });

  it("en texto plano, el clic derecho no abre nada", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="" text="ir a https://x.com" allowRemote={false} accountId={1} />);
    const ev = new MouseEvent("auxclick", { bubbles: true, cancelable: true, button: 2 });
    fireEvent(screen.getByRole("link", { name: "https://x.com" }), ev);
    expect(svc.OpenExternal).not.toHaveBeenCalled();
  });

  it("en texto plano, Ctrl+clic abre afuera y no navega", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="" text="ir a https://x.com" allowRemote={false} accountId={1} />);
    const link = screen.getByRole("link", { name: "https://x.com" });
    expect(fireEvent.click(link, { ctrlKey: true })).toBe(false);
    expect(fireEvent.click(link, { metaKey: true })).toBe(false);
    expect(svc.OpenExternal).toHaveBeenCalledTimes(2);
  });
});

describe("SafeHtmlFrame con HTML", () => {
  const frameOf = () => screen.getByTitle("Contenido del correo") as HTMLIFrameElement;
  const send = (data: unknown, source: Window | null) =>
    act(() => {
      window.dispatchEvent(new MessageEvent("message", { data, source }));
    });

  it("un enlace avisado por el iframe se abre afuera", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="<p>x</p>" text="" allowRemote={false} accountId={7} />);
    send({ kind: "link", href: "https://x.y/" }, frameOf().contentWindow);
    expect(svc.OpenExternal).toHaveBeenCalledWith("https://x.y/");
  });

  it("los mailto: abren el redactor con la cuenta y no el navegador", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="<p>x</p>" text="" allowRemote={false} accountId={7} />);
    send({ kind: "link", href: "mailto:a@x.com" }, frameOf().contentWindow);
    expect(svc.OpenMailto).toHaveBeenCalledWith("mailto:a@x.com", 7);
    expect(svc.OpenExternal).not.toHaveBeenCalled();
  });

  it("ignora mensajes que no vienen de su iframe", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    render(<SafeHtmlFrame html="<p>x</p>" text="" allowRemote={false} accountId={7} />);
    send({ kind: "link", href: "https://x.y/" }, window);
    send({ kind: "link", href: "https://x.y/" }, null);
    expect(svc.OpenExternal).not.toHaveBeenCalled();
  });

  it("toma la altura que avisa el iframe", () => {
    render(<SafeHtmlFrame html="<p>x</p>" text="" allowRemote={false} accountId={7} />);
    send({ kind: "height", height: 321 }, frameOf().contentWindow);
    expect(frameOf().style.height).toBe("321px");
    send({ kind: "height", height: "9999" }, frameOf().contentWindow);
    expect(frameOf().style.height).toBe("321px");
  });

  it("al desmontarse deja de escuchar", () => {
    vi.mocked(svc.OpenExternal).mockClear();
    const { unmount } = render(<SafeHtmlFrame html="<p>x</p>" text="" allowRemote={false} accountId={7} />);
    const win = frameOf().contentWindow;
    unmount();
    send({ kind: "link", href: "https://x.y/" }, win);
    expect(svc.OpenExternal).not.toHaveBeenCalled();
  });
});
