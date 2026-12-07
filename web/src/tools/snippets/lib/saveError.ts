export function saveErrorMessage(status: number | undefined): string {
  if (status === 400) return "Enter some text to save.";
  if (status === 413) return "That text is over the 1 MB limit.";
  return "Save failed.";
}
