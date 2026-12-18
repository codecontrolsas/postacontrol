import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterAll, afterEach } from "vitest";

afterEach(() => cleanup());

// El runtime de Wails, al importarse, deja un setInterval de 50 ms que toca window.
// Si un archivo de tests termina antes, el intervalo salta con jsdom ya desmontado
// y vitest marca el run como fallido aunque todos los tests pasen.
afterAll(() => new Promise((r) => setTimeout(r, 60)));

// jsdom no trae ResizeObserver y Radix (Switch, Select) lo usa.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
