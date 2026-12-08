try {
  const { default: css } = await import("./appearance.js");
  if (typeof css === "string") postMessage(css);
} catch {
  // The native page needs no result from this optional script.
}
