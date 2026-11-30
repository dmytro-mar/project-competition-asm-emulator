// Everything the page uses from CodeMirror, bundled into one module so the page needs no
// package manager or CDN at runtime.
export { EditorSelection, EditorState, StateEffect, StateField, RangeSet, RangeSetBuilder } from "@codemirror/state";
export {
  EditorView,
  GutterMarker,
  gutter,
  gutterLineClass,
  keymap,
  lineNumbers,
  highlightActiveLine,
  highlightActiveLineGutter,
  drawSelection,
  Decoration,
} from "@codemirror/view";
export { history, historyKeymap, defaultKeymap, indentWithTab } from "@codemirror/commands";
export { StreamLanguage, StringStream, HighlightStyle, syntaxHighlighting, bracketMatching } from "@codemirror/language";
export { linter, lintGutter, setDiagnostics, forceLinting } from "@codemirror/lint";
export { searchKeymap, highlightSelectionMatches } from "@codemirror/search";
export { tags } from "@lezer/highlight";
export { vscodeKeymap } from "@replit/codemirror-vscode-keymap";
