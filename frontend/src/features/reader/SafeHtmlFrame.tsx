import { useEffect, useMemo, useRef } from "react";
import { toast } from "sonner";
import * as svc from "../../../bindings/postacontrol/app/mailservice";
import { errorMessage } from "@/lib/errors";
import { linkify } from "@/lib/linkify";
import { buildSrcDoc } from "@/lib/srcdoc";

// Los mailto: abren el redactor de PostaControl con la cuenta del correo.
function openLink(href: string, accountId: number): void {
  const open = /^mailto:/i.test(href) ? svc.OpenMailto(href, accountId) : svc.OpenExternal(href);
  open.catch((e) => toast.error(errorMessage(e)));
}

type Props = { html: string; text: string; allowRemote: boolean; accountId: number; bare?: boolean };

type FrameMessage = { kind?: unknown; href?: unknown; height?: unknown };

// El cuerpo del correo vive en un iframe aislado: sandbox de origen opaco y
// sin popups, CSP que solo deja correr el script puente (frameBridge). El
// puente avisa por postMessage los clics en enlaces, que salen al navegador o
// al redactor, y la altura del documento.
export function SafeHtmlFrame({ html, text, allowRemote, accountId, bare = false }: Props) {
  const margin = bare ? "mt-1" : "m-6";
  const ref = useRef<HTMLIFrameElement>(null);
  const srcDoc = useMemo(
    () => (html ? buildSrcDoc(html, { allowRemote, bridge: true }) : ""),
    [html, allowRemote],
  );
  // Solo se atienden mensajes de este iframe: los demás frames también
  // pueden escribirle a la ventana.
  useEffect(() => {
    if (!html) return;
    const onMessage = (ev: MessageEvent) => {
      const frame = ref.current;
      if (!frame || ev.source === null || ev.source !== frame.contentWindow) return;
      const msg = (ev.data ?? {}) as FrameMessage;
      if (msg.kind === "link" && typeof msg.href === "string" && msg.href !== "") {
        openLink(msg.href, accountId);
      } else if (msg.kind === "height" && typeof msg.height === "number" && Number.isFinite(msg.height)) {
        frame.style.height = `${Math.max(0, Math.ceil(msg.height))}px`;
      }
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, [html, accountId]);

  if (!html) {
    return (
      <div className={`${margin} whitespace-pre-wrap rounded-lg bg-white p-4 text-sm text-neutral-900 shadow-sm`}>
        {linkify(text).map((p, i) =>
          p.kind === "link" ? (
            <a
              key={i}
              href={p.href}
              className="text-primary underline underline-offset-2"
              // Clic, Ctrl/Cmd+clic y clic del medio: nunca navega ni abre
              // una ventana del webview; el enlace sale por openLink.
              onClick={(ev) => {
                ev.preventDefault();
                openLink(p.href, accountId);
              }}
              onAuxClick={(ev) => {
                if (ev.button !== 1) return;
                ev.preventDefault();
                openLink(p.href, accountId);
              }}
            >
              {p.text}
            </a>
          ) : (
            p.text
          ),
        )}
      </div>
    );
  }

  return (
    <div className={`${margin} overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-border`}>
      <iframe
        ref={ref}
        title="Contenido del correo"
        sandbox="allow-scripts"
        srcDoc={srcDoc}
        className="block w-full border-0 bg-white"
      />
    </div>
  );
}
