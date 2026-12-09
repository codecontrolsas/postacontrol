import { createHash } from "node:crypto";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { FRAME_SCRIPT, FRAME_SCRIPT_HASH } from "./frameBridge";

type Msg = { kind: string; href?: string; height?: number };

let posted: Msg[];
let resize: () => void;
let doc: Document;

// Corre el script en un documento nuevo con un parent y un ResizeObserver
// falsos: son los únicos globales que usa.
function runBridge() {
  posted = [];
  doc = document.implementation.createHTMLDocument();
  const parent = { postMessage: (m: Msg) => posted.push(m) };
  class FakeObserver {
    constructor(cb: () => void) {
      resize = cb;
    }
    observe() {}
  }
  new Function("document", "parent", "ResizeObserver", FRAME_SCRIPT)(doc, parent, FakeObserver);
}

function click(target: Element, init: MouseEventInit = {}, type = "click") {
  const ev = new MouseEvent(type, { bubbles: true, cancelable: true, ...init });
  target.dispatchEvent(ev);
  return ev;
}

describe("FRAME_SCRIPT", () => {
  beforeEach(() => {
    runBridge();
  });

  it("el hash de la CSP corresponde al script", () => {
    const sha = createHash("sha256").update(FRAME_SCRIPT).digest("base64");
    expect(FRAME_SCRIPT_HASH).toBe(`sha256-${sha}`);
  });

  it("un clic en un enlace avisa al padre y no navega", () => {
    doc.body.innerHTML = '<a href="https://x.y/"><span id="in">x</span></a>';
    const ev = click(doc.getElementById("in")!);
    expect(ev.defaultPrevented).toBe(true);
    expect(posted).toContainEqual({ kind: "link", href: "https://x.y/" });
  });

  it("Ctrl+clic y clic del medio también salen por el padre", () => {
    doc.body.innerHTML = '<a id="a" href="https://x.y/">x</a>';
    const a = doc.getElementById("a")!;
    expect(click(a, { ctrlKey: true }).defaultPrevented).toBe(true);
    expect(click(a, { button: 1 }, "auxclick").defaultPrevented).toBe(true);
    expect(posted.filter((m) => m.kind === "link")).toHaveLength(2);
  });

  it("el clic derecho no abre nada", () => {
    doc.body.innerHTML = '<a id="a" href="https://x.y/">x</a>';
    click(doc.getElementById("a")!, { button: 2 }, "auxclick");
    expect(posted.filter((m) => m.kind === "link")).toHaveLength(0);
  });

  it("ignora los <a> de SVG y los enlaces sin href", () => {
    doc.body.innerHTML =
      '<svg><a href="https://x.y/"><text id="t">x</text></a></svg><a id="n">sin href</a>';
    expect(click(doc.getElementById("t")!).defaultPrevented).toBe(false);
    expect(click(doc.getElementById("n")!).defaultPrevented).toBe(false);
    expect(posted.filter((m) => m.kind === "link")).toHaveLength(0);
  });

  // No depende solo del ResizeObserver, que espera a que se pinte un cuadro.
  it("avisa la altura al cargar el documento y cada imagen", () => {
    vi.spyOn(doc.documentElement, "getBoundingClientRect").mockReturnValue({ height: 50 } as DOMRect);
    doc.dispatchEvent(new Event("DOMContentLoaded"));
    doc.body.innerHTML = "<img id='i'>";
    doc.getElementById("i")!.dispatchEvent(new Event("load"));
    expect(posted.filter((m) => m.kind === "height")).toHaveLength(2);
  });

  it("avisa la altura del documento cuando cambia", () => {
    vi.spyOn(doc.documentElement, "getBoundingClientRect").mockReturnValue({ height: 120.2 } as DOMRect);
    resize();
    expect(posted).toContainEqual({ kind: "height", height: 121 });
  });
});
