export class EditState {
  isEditing = $state(false);
  isSaving = $state(false);
  version = $state(0);

  start(): void {
    this.isEditing = true;
  }

  close(): void {
    this.isEditing = false;
    this.version += 1;
  }
}
