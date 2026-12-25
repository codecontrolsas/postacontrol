import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

vi.mock("../../../bindings/postacontrol/app/mailservice", () => ({
  TaskLinksForMessage: vi.fn(() => Promise.resolve([])),
  InviteForMessage: vi.fn(() => Promise.resolve({ found: false })),
  GetMessage: vi.fn(),
  ListMessages: vi.fn(),
  ListFolders: vi.fn(() => Promise.resolve([])),
  ContactForEmail: vi.fn(() => Promise.resolve(null)),
  ListLabels: vi.fn(() => Promise.resolve([])),
  UnsubscribeInfo: vi.fn(() => Promise.resolve({ available: false, oneClick: false, url: "", mailto: "" })),
}));
vi.mock("../compose/ComposerContext", () => ({ useComposer: () => ({ openFrom: vi.fn() }) }));

import * as svc from "../../../bindings/postacontrol/app/mailservice";
import type { MessageDetail, MessageSummary } from "../../../bindings/postacontrol/core/model/models";
import { useMessages } from "@/lib/queries";
import type { ShellState } from "../layout/MailShell";
import { MessageView } from "./MessageView";

const view = { kind: "folder", folderId: 3 } as const;
const summary = {
  id: 1, accountId: 7, folderId: 3, uid: 1, from: { name: "Ana", email: "ana@x.y" }, subject: "Presupuesto",
  snippet: "", date: "2026-10-20T10:00:00Z", seen: false, flagged: false, answered: false, hasAttachments: false, labels: [],
} as unknown as MessageSummary;

function List() {
  return <p>{useMessages(view, false).data ? "lista lista" : ""}</p>;
}

it("mientras baja el correo muestra asunto y remitente de la lista, y un loader en el cuerpo", async () => {
  vi.mocked(svc.ListMessages).mockResolvedValue([summary]);
  let resolve!: (m: MessageDetail) => void;
  vi.mocked(svc.GetMessage).mockReturnValue(
    new Promise<MessageDetail>((r) => (resolve = r)) as ReturnType<typeof svc.GetMessage>,
  );
  const client = new QueryClient();
  const tree = (messageId: number | null) => (
    <QueryClientProvider client={client}>
      <List />
      <MessageView accounts={[]} state={{ view, messageId, search: null, selectMessage: vi.fn() } as unknown as ShellState} />
    </QueryClientProvider>
  );
  const { rerender } = render(tree(null));
  await screen.findByText("lista lista");
  rerender(tree(1));

  expect(screen.getByRole("heading", { name: "Presupuesto" })).toBeInTheDocument();
  expect(screen.getByText("Ana")).toBeInTheDocument();
  expect(screen.getByRole("status", { name: "Cargando el correo" })).toBeInTheDocument();

  await act(async () =>
    resolve({
      ...summary, seen: true, messageId: "", inReplyTo: "", references: null, to: null, cc: null, replyTo: null,
      html: "", text: "El cuerpo", hasRemoteImages: false, remoteImagesTrusted: false, attachments: null,
    } as unknown as MessageDetail),
  );
  expect(await screen.findByText("El cuerpo")).toBeInTheDocument();
  expect(screen.queryByRole("status", { name: "Cargando el correo" })).toBeNull();
});
