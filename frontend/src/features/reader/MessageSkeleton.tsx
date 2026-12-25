import type { MessageSummary } from "../../../bindings/postacontrol/core/model/models";
import { Loading } from "@/components/Loading";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Skeleton } from "@/components/ui/skeleton";
import { fullDate, initials } from "@/lib/format";

function BodyBars() {
  return (
    <Loading label="Cargando el correo" className="m-6 space-y-3">
      <Skeleton className="h-3.5 w-11/12" />
      <Skeleton className="h-3.5 w-full" />
      <Skeleton className="h-3.5 w-4/5" />
      <Skeleton className="h-3.5 w-2/3" />
    </Loading>
  );
}

// Lo que se ve mientras se baja un correo. Con la fila de la lista a mano
// (summary) el asunto, el remitente y la fecha aparecen al instante, en el
// mismo lugar que van a tener, y solo late el cuerpo.
export function MessageSkeleton({ summary, embedded }: { summary?: MessageSummary; embedded: boolean }) {
  // En un hilo el asunto y el remitente ya están arriba.
  if (embedded) return <BodyBars />;
  return (
    <div className="flex h-full flex-col">
      {/* El alto de la barra de acciones, para que nada salte al llegar. */}
      <div className="h-11 shrink-0 border-b" />
      {summary && (
        <div className="space-y-3 px-6 pt-5">
          <h1 className="text-lg font-semibold leading-snug">{summary.subject || "(sin asunto)"}</h1>
          <div className="flex items-start gap-3">
            <Avatar className="size-9">
              <AvatarFallback>{initials(summary.from.name, summary.from.email)}</AvatarFallback>
            </Avatar>
            <div className="min-w-0 flex-1 text-sm">
              <p className="truncate font-medium">{summary.from.name || summary.from.email}</p>
              <p className="truncate text-xs text-muted-foreground">{fullDate(summary.date)}</p>
            </div>
          </div>
        </div>
      )}
      <BodyBars />
    </div>
  );
}
