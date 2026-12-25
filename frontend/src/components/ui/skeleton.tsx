import { cn } from "@/lib/utils";

// Una barra gris que late mientras se carga algo.
export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden className={cn("rounded-md bg-muted motion-safe:animate-pulse", className)} />;
}
