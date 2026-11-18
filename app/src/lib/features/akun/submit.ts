import type { SubmitFunction } from '$app/forms';
import { isServerFailure, retryToast } from '#lib/domain/feedback.ts';
import { focusFirstInvalid } from '#lib/ui/focus.ts';
import type { Toasts } from '#lib/ui/toast.svelte.ts';

export interface SubmitFeedback {
  toasts: Toasts;
  success: string;
  reset: boolean;
  onBusy: (isBusy: boolean) => void;
}

export function submitWithFeedback(feedback: SubmitFeedback): SubmitFunction {
  return ({ formElement }) => {
    feedback.onBusy(true);
    return async ({ result, update }) => {
      await update({ reset: feedback.reset });
      feedback.onBusy(false);
      if (result.type === 'success') {
        feedback.toasts.show({ tone: 'berhasil', message: feedback.success });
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
