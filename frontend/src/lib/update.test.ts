import { describe, expect, it, vi } from "vitest";

vi.mock("../../bindings/postacontrol/app/mailservice", () => ({}));

import { releaseNotes } from "./update";

describe("releaseNotes", () => {
  it("muestra las novedades en texto plano y corta en la instalación", () => {
    const md =
      "Más rápido.\r\n\r\n## Novedades\r\n\r\n- **Abrir:** usa `j` y [esto](https://x.y).\n\n## Instalación\n\n- sudo dnf install";
    expect(releaseNotes(md)).toEqual([
      { kind: "text", text: "Más rápido." },
      { kind: "heading", text: "Novedades" },
      { kind: "item", text: "Abrir: usa j y esto." },
    ]);
  });

  it("sin notas no devuelve nada", () => {
    expect(releaseNotes("")).toEqual([]);
  });
});
