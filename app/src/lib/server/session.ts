import type { RequestEvent } from '@sveltejs/kit';
import { callApi } from './api';
import { ACCESS_COOKIE, REFRESH_COOKIE } from './cookies';

export interface CurrentUser {
  fullName: string;
  email: string;
  isVerified: boolean;
  shouldPromptPasskey: boolean;
  stepUpUntil: string | null;
}

interface ProfileResponse {
  full_name: string;
  email: string;
  is_verified: boolean;
  should_prompt_passkey: boolean;
  step_up_until: string | null;
}

const UNAUTHORIZED = 401;

export async function refreshIfNeeded(event: RequestEvent): Promise<void> {
  if (event.cookies.get(ACCESS_COOKIE) || !event.cookies.get(REFRESH_COOKIE)) return;
  await refresh(event);
}

export async function loadCurrentUser(event: RequestEvent): Promise<CurrentUser | null> {
  if (!event.cookies.get(ACCESS_COOKIE)) return null;
  const first = await fetchProfile(event);
  if (first.status !== UNAUTHORIZED || !event.cookies.get(REFRESH_COOKIE)) return first.user;
  await refresh(event);
  return (await fetchProfile(event)).user;
}

async function refresh(event: RequestEvent): Promise<void> {
  await callApi(event, { method: 'POST', path: '/auth/refresh' });
}

async function fetchProfile(
  event: RequestEvent,
): Promise<{ status: number; user: CurrentUser | null }> {
  const result = await callApi<ProfileResponse>(event, { method: 'GET', path: '/auth/me' });
  const profile = result.envelope.data;
  if (result.status !== 200 || !profile) return { status: result.status, user: null };
  return {
    status: result.status,
    user: {
      fullName: profile.full_name,
      email: profile.email,
      isVerified: profile.is_verified,
      shouldPromptPasskey: profile.should_prompt_passkey,
      stepUpUntil: profile.step_up_until,
    },
  };
}
