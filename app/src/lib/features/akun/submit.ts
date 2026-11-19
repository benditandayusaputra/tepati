import type { SubmitFunction } from '$app/forms';
import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
import { focusFirstInvalid } from '#lib/ui/focus.ts';
import type { Toasts } from '#lib/ui/toast.svelte.ts';

export interface SubmitFeedback {
  toasts: Toasts;
  success: string;
  reset: boolean;
  onBusy: (isBusy: boolean) => void;
  onSaved?: () => void;
  prepare?: (formData: FormData) => Promise<string>;
}

export function submitWithFeedback(feedback: SubmitFeedback): SubmitFunction {
  return async ({ formData, cancel }) => {
    feedback.onBusy(true);
    const problem = feedback.prepare ? await feedback.prepare(formData) : '';
    if (problem) {
      feedback.onBusy(false);
      feedback.toasts.show({ tone: 'gagal', message: problem });
      cancel();
      return;
    }
    return async ({ result, update, formElement }) => {
      await update({ reset: feedback.reset });
      feedback.onBusy(false);
      if (result.type === 'success') {
        feedback.toasts.show({ tone: 'berhasil', message: feedback.success });
        feedback.onSaved?.();
        return;
      }
      if (result.type !== 'failure') return;
      if (isServerFailure({ status: result.status })) {
        const message = typeof result.data?.message === 'string' ? result.data.message : '';
        feedback.toasts.show(retryToast(message, () => formElement.requestSubmit()));
        return;
      }
      await focusFirstInvalid(formElement);
    };
  };
}
