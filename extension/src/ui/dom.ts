export function el<K extends keyof HTMLElementTagNameMap>(tag: K, className = "", text?: string): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

export function button(className: string, label?: string): HTMLButtonElement {
  const node = el("button", className, label);
  node.type = "button";
  return node;
}

export function iconNode(svg: string, size?: number): HTMLElement {
  const holder = el("span");
  holder.style.display = "inline-flex";
  holder.innerHTML = svg;
  const root = holder.querySelector("svg");
  if (root && size !== undefined) {
    root.setAttribute("width", String(size));
    root.setAttribute("height", String(size));
  }
  return holder;
}

export function iconButton(svg: string, label: string, small = false): HTMLButtonElement {
  const node = button(small ? "frc-icon-btn small" : "frc-icon-btn");
  node.setAttribute("aria-label", label);
  node.title = label;
  node.innerHTML = svg;
  return node;
}

export function labeledButton(className: string, svg: string, label: string): HTMLButtonElement {
  const node = button(className);
  node.append(iconNode(svg, 16), document.createTextNode(label));
  return node;
}

export function setPixels(node: HTMLElement, box: { left: number; top: number; width?: number; height?: number }): void {
  node.style.left = `${box.left}px`;
  node.style.top = `${box.top}px`;
  if (box.width !== undefined) node.style.width = `${box.width}px`;
  if (box.height !== undefined) node.style.height = `${box.height}px`;
}

export function nextFrames(count = 2): Promise<void> {
  return new Promise((resolve) => {
    const step = (left: number): void => {
      if (left === 0) resolve();
      else requestAnimationFrame(() => step(left - 1));
    };
    step(count);
  });
}
