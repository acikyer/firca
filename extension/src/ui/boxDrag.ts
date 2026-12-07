import { currentView } from "./stage";

const DRAG_THRESHOLD = 4;
const EDGE_MARGIN = 8;

export interface DragBounds {
  x: number;
  y: number;
}

export function clampBoxPosition(x: number, y: number, boxWidth: number, boxHeight: number): DragBounds {
  const view = currentView();
  const maxX = Math.max(EDGE_MARGIN, view.width - EDGE_MARGIN - boxWidth);
  const maxY = Math.max(EDGE_MARGIN, view.height - EDGE_MARGIN - boxHeight);
  return {
    x: Math.min(Math.max(x, EDGE_MARGIN), maxX),
    y: Math.min(Math.max(y, EDGE_MARGIN), maxY),
  };
}

// Lets the user drag any Firca dialog by its top bar while keeping clicks on buttons working.
export function enableBoxDrag(
  shell: HTMLElement,
  handle: HTMLElement,
  onMove: (pos: DragBounds) => void,
): () => void {
  let state: { startX: number; startY: number; boxX: number; boxY: number; moved: boolean } | null = null;
  let suppressClick = false;

  const onMoveEvent = (event: PointerEvent): void => {
    if (!state) return;
    const dx = event.clientX - state.startX;
    const dy = event.clientY - state.startY;
    if (!state.moved && Math.abs(dx) <= DRAG_THRESHOLD && Math.abs(dy) <= DRAG_THRESHOLD) return;
    state.moved = true;
    shell.classList.add("is-dragging");
    onMove(clampBoxPosition(state.boxX + dx, state.boxY + dy, shell.offsetWidth, shell.offsetHeight));
  };

  const finish = (): void => {
    if (!state) return;
    if (state.moved) suppressClick = true;
    state = null;
    shell.classList.remove("is-dragging");
    window.removeEventListener("pointermove", onMoveEvent, true);
    window.removeEventListener("pointerup", finish, true);
    window.removeEventListener("pointercancel", finish, true);
  };

  const onDown = (event: PointerEvent): void => {
    if (event.button !== 0) return;
    const target = event.target as HTMLElement | null;
    if (target?.closest(".frc-icon-btn")) return;
    state = {
      startX: event.clientX,
      startY: event.clientY,
      boxX: Number.parseFloat(shell.style.left) || 0,
      boxY: Number.parseFloat(shell.style.top) || 0,
      moved: false,
    };
    window.addEventListener("pointermove", onMoveEvent, true);
    window.addEventListener("pointerup", finish, true);
    window.addEventListener("pointercancel", finish, true);
  };

  const onClickCapture = (event: MouseEvent): void => {
    if (!suppressClick) return;
    suppressClick = false;
    event.preventDefault();
    event.stopPropagation();
  };

  handle.addEventListener("pointerdown", onDown);
  handle.addEventListener("click", onClickCapture, true);
  return () => {
    finish();
    handle.removeEventListener("pointerdown", onDown);
    handle.removeEventListener("click", onClickCapture, true);
  };
}
