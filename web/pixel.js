"use strict";

// Picks one font pixel as a whole number of device pixels (k) and derives every size from it:
// --px is one font pixel and --text is the 11-pixel Departure Mono grid. Frames and text then
// share a grid and never land between device pixels, which would blur them.
//
// k is the largest value at which the text columns each panel needs still fit the window. The
// side-by-side workbench is used only when it fits at a readable size; otherwise panels stack.
(() => {
  const FONT_GRID = 11;
  const GLYPH_WIDTH = 7;
  const LINE_HEIGHT = FONT_GRID * 1.2;

  // Columns: the longest sample line plus line numbers, and a memory row "> x3000  xE002  LEA R0, x3003".
  const EDITOR_COLUMNS = 46;
  const DEBUGGER_COLUMNS = 32;
  const STACKED_COLUMNS = 46;

  // Font pixels of padding, gaps, bevels and gutters around the text, measured from the stylesheet.
  const WIDE_CHROME = 110;
  const STACKED_CHROME = 60;

  // Text smaller than this many CSS pixels is hard to read on any screen.
  const MIN_TEXT = 13;
  const WIDE_ROWS = 26;

  function fit() {
    const dpr = window.devicePixelRatio || 1;
    const width = document.documentElement.clientWidth * dpr;
    const height = window.innerHeight * dpr;

    const wideByWidth = Math.floor(width / ((EDITOR_COLUMNS + DEBUGGER_COLUMNS) * GLYPH_WIDTH + WIDE_CHROME));
    const wideByHeight = Math.floor(height / (WIDE_ROWS * LINE_HEIGHT));
    const wide = Math.min(wideByWidth, wideByHeight);
    const readable = Math.ceil((MIN_TEXT * dpr) / FONT_GRID);

    const useWide = wide >= readable;
    const k = useWide ? wide : Math.max(1, Math.floor(width / (STACKED_COLUMNS * GLYPH_WIDTH + STACKED_CHROME)));

    const root = document.documentElement;
    root.dataset.layout = useWide ? "wide" : "stacked";
    root.style.setProperty("--px", `${k / dpr}px`);
    root.style.setProperty("--text", `${(FONT_GRID * k) / dpr}px`);
  }

  fit();
  window.addEventListener("resize", fit);
})();
