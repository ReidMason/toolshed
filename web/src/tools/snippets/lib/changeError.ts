export const blankNameMessage = "Enter a name for the Snippet.";

export function changeErrorMessage(status: number | undefined): string {
  if (status === 404) return "This Snippet no longer exists.";
  if (status === 400) return blankNameMessage;
  return "Something went wrong.";
}

export class ChangeError extends Error {
  constructor(status: number | undefined) {
    super(changeErrorMessage(status));
  }
}
