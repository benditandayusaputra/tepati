import type { CurrentUser } from '#lib/server/session.ts';

declare global {
  namespace App {
    interface Locals {
      user: CurrentUser | null;
    }
  }
}

export {};
