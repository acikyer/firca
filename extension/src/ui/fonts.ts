const FACES = [
  { family: "FircaInter", file: "fonts/inter-latin-ext.woff2", weight: "100 900" },
  { family: "FircaMono", file: "fonts/jetbrains-mono-500.woff2", weight: "500" },
] as const;

export async function loadFonts(): Promise<void> {
  await Promise.all(
    FACES.map(async (face) => {
      try {
        const font = new FontFace(face.family, `url(${chrome.runtime.getURL(face.file)})`, {
          weight: face.weight,
          style: "normal",
          display: "swap",
        });
        document.fonts.add(font);
        await font.load();
      } catch (error) {
        console.error(`firca: font ${face.family} did not load, the system font stack is used`, error);
      }
    }),
  );
}
