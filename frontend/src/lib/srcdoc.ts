import { FRAME_SCRIPT, FRAME_SCRIPT_HASH } from "./frameBridge";

const BASE_CSS =
  "body{margin:16px;font:14px/1.5 system-ui;color:#111;background:#fff;word-wrap:break-word} img{max-width:100%;height:auto}";

type Opts = { allowRemote: boolean; bridge?: boolean };

function csp({ allowRemote, bridge }: Opts): string {
  const scripts = bridge ? ` script-src '${FRAME_SCRIPT_HASH}';` : "";
  return `default-src 'none';${scripts} style-src 'unsafe-inline'; img-src data:${allowRemote ? " https: http:" : ""}; font-src data:`;
}

// El HTML ya llega sanitizado por Go. Acá solo se arma el documento con su CSP
// y, a pedido, se activan las imágenes remotas (data-remote-src -> src).
// Con bridge, suma el script que avisa clics y altura al padre (frameBridge).
export function buildSrcDoc(cleanHtml: string, opts: Opts): string {
  const parsed = new DOMParser().parseFromString(cleanHtml, "text/html");
  if (opts.allowRemote) {
    for (const el of parsed.querySelectorAll("[data-remote-src]")) {
      el.setAttribute("src", el.getAttribute("data-remote-src") ?? "");
      el.removeAttribute("data-remote-src");
    }
  }
  // DOMParser manda a <head> los <style> iniciales del fragmento: se conservan.
  const headStyles = Array.from(parsed.head.querySelectorAll("style"))
    .map((s) => s.outerHTML)
    .join("");
  return (
    `<!doctype html><html><head><meta charset="utf-8">` +
    `<meta http-equiv="Content-Security-Policy" content="${csp(opts)}">` +
    `<base target="_blank"><style>${BASE_CSS}</style>${headStyles}` +
    (opts.bridge ? `<script>${FRAME_SCRIPT}</script>` : "") +
    `</head>` +
    `<body>${parsed.body.innerHTML}</body></html>`
  );
}
