import type { Session } from "./models";
import { downloadFile } from "./download";

let csrf = "";
let reauthenticate: (() => Promise<boolean>) | undefined;
export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}
export function setVerification(handler: () => Promise<boolean>) {
  reauthenticate = handler;
}

export async function request<T>(
  path: string,
  method = "GET",
  body?: unknown,
): Promise<T> {
  const response = await fetch("/api" + path, {
    method,
    credentials: "same-origin",
    headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) {
    const data = (await response.json()) as { error: string };
    if (response.status === 401 && path !== "/login" && path !== "/reauth")
      window.dispatchEvent(new Event("session-expired"));
    throw new ApiError(response.status, data.error);
  }
  return response.json() as Promise<T>;
}
export async function getSession(): Promise<Session> {
  const result = await request<Session>("/status");
  csrf = result.csrf ?? "";
  return result;
}
export async function sensitive<T>(action: () => Promise<T>): Promise<T> {
  try {
    return await action();
  } catch (error) {
    if (
      error instanceof ApiError &&
      error.status === 428 &&
      reauthenticate &&
      (await reauthenticate())
    )
      return action();
    throw error;
  }
}
export async function downloadBackup(password: string): Promise<void> {
  await sensitive(async () => {
    const response = await fetch("/api/backups/export", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify({ password }),
    });
    if (!response.ok) {
      const data = await response.json();
      if (response.status === 401)
        window.dispatchEvent(new Event("session-expired"));
      throw new ApiError(response.status, data.error);
    }
    const filename =
      response.headers
        .get("Content-Disposition")
        ?.match(/filename="([^"]+)"/)?.[1] ?? "servego.sgb";
    downloadFile(filename, await response.blob());
  });
}
export function message(error: unknown): string {
  return error instanceof Error ? error.message : "操作失败";
}
