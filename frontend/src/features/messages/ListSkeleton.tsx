import { Loading } from "@/components/Loading";
import { Skeleton } from "@/components/ui/skeleton";

// Filas de mentira mientras llega la lista de correos o de conversaciones.
export function ListSkeleton() {
  return (
    <Loading label="Cargando correos">
      {Array.from({ length: 8 }, (_, i) => (
        <div key={i} className="space-y-2 border-b px-4 py-3">
          <div className="flex justify-between gap-4">
            <Skeleton className="h-3.5 w-1/3" />
            <Skeleton className="h-3 w-10" />
          </div>
          <Skeleton className="h-3.5 w-2/3" />
          <Skeleton className="h-3 w-5/6" />
        </div>
      ))}
    </Loading>
  );
}
