import {
  CloudOffIcon,
  KeyRoundIcon,
  LoaderCircleIcon,
  SignalIcon,
  SignalMediumIcon,
  TriangleAlertIcon,
  type LucideIcon,
} from "lucide-react";
import { useState } from "react";
import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { Account } from "../../../bindings/postacontrol/core/model/models";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { connDetail, connSummary, type ConnLevel } from "@/lib/conn";
import { requestPassword, toastSyncError } from "@/lib/events";
import { useConnStatus } from "@/lib/queries";
import { cn } from "@/lib/utils";

const ICON: Record<ConnLevel, LucideIcon> = {
  connecting: LoaderCircleIcon,
  online: SignalIcon,
  slow: SignalMediumIcon,
  partial: TriangleAlertIcon,
  offline: CloudOffIcon,
  auth: KeyRoundIcon,
};

const TONE: Record<ConnLevel, string> = {
  connecting: "text-muted-foreground motion-safe:animate-spin",
  online: "text-emerald-600 dark:text-emerald-400",
  slow: "text-amber-600 dark:text-amber-400",
  partial: "text-amber-600 dark:text-amber-400",
  offline: "text-destructive",
  auth: "text-amber-600 dark:text-amber-400",
};

// Cómo está la conexión con los servidores de correo, al pie de la barra
// lateral. Al tocarlo muestra el detalle de cada cuenta.
export function ConnIndicator({ accounts, compact = false }: { accounts: Account[]; compact?: boolean }) {
  const [open, setOpen] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const statuses = useConnStatus(open).data ?? [];
  const summary = connSummary(accounts, statuses);
  if (!summary) return null;

  const Icon = ICON[summary.level];
  const icon = <Icon className={TONE[summary.level]} />;
  const rows = accounts.flatMap((account) => {
    const status = statuses.find((s) => s.accountId === account.id);
    return status ? [{ account, status, state: status.state as string }] : [];
  });
  const down = rows.filter((r) => r.state === "offline").map((r) => r.account.id);

  const retry = async () => {
    setRetrying(true);
    await Promise.all(down.map((id) => svc.SyncAccount(id).catch((e) => toastSyncError(id, e))));
    setRetrying(false);
  };

  const name = `Conexión: ${summary.label}`;
  return (
    <Popover open={open} onOpenChange={setOpen}>
      {compact ? (
        <Tooltip>
          <TooltipTrigger asChild>
            <PopoverTrigger asChild>
              <Button variant="ghost" size="icon" aria-label={name}>
                {icon}
              </Button>
            </PopoverTrigger>
          </TooltipTrigger>
          <TooltipContent side="right">{summary.label}</TooltipContent>
        </Tooltip>
      ) : (
        <PopoverTrigger asChild>
          <Button variant="ghost" className="w-full justify-start" aria-label={name} title={summary.label}>
            {icon}
            <span className="min-w-0 truncate">{summary.label}</span>
          </Button>
        </PopoverTrigger>
      )}
      <PopoverContent side={compact ? "right" : "top"} align={compact ? "end" : "start"} className="gap-3 p-3">
        <p className="font-medium">Conexión con el correo</p>
        <ul className="-m-1 max-h-[50vh] space-y-2 overflow-y-auto p-1">
          {rows.map(({ account, status, state }) => (
            <li key={account.id} className="flex items-center gap-2">
              <span
                className="size-2.5 shrink-0 rounded-full"
                style={{ backgroundColor: account.color || "var(--muted-foreground)" }}
                aria-hidden
              />
              <div className="min-w-0 flex-1">
                <p className="truncate" title={account.email}>{account.displayName || account.email}</p>
                <p className={cn("text-xs text-muted-foreground", state === "offline" && "text-destructive")}>
                  {connDetail(status)}
                </p>
              </div>
              {state === "auth" && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    setOpen(false);
                    requestPassword(account.id);
                  }}
                >
                  Cambiar
                </Button>
              )}
            </li>
          ))}
        </ul>
        {down.length > 0 && (
          <Button variant="outline" size="sm" disabled={retrying} onClick={() => void retry()}>
            {retrying ? "Reintentando…" : "Reintentar"}
          </Button>
        )}
      </PopoverContent>
    </Popover>
  );
}
