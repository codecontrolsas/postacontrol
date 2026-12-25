import { cn } from "@/lib/utils";

// Envuelve un loader: aparece recién a los 150 ms, para que lo que ya está en
// la PC (casi siempre) no parpadee, y lo anuncia a los lectores de pantalla.
export function Loading({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <div
      role="status"
      aria-busy
      aria-label={label}
      className={cn("animate-in fade-in fill-mode-backwards delay-150 duration-200", className)}
    >
      {children}
    </div>
  );
}
