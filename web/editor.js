import {
  Decoration,
  EditorSelection,
  EditorState,
  EditorView,
  GutterMarker,
  HighlightStyle,
  RangeSet,
  StateEffect,
  StateField,
  StreamLanguage,
  drawSelection,
  gutter,
  highlightActiveLineGutter,
  highlightSelectionMatches,
  history,
  indentWithTab,
  keymap,
  lineNumbers,
  lintGutter,
  setDiagnostics,
  syntaxHighlighting,
  tags,
  vscodeKeymap,
} from "./vendor/codemirror.js";
import { lc3 } from "./lc3-syntax.js";

const language = StreamLanguage.define({
  ...lc3,
  tokenTable: {
    instruction: tags.keyword,
    directive: tags.processingInstruction,
    register: tags.variableName,
    label: tags.labelName,
    number: tags.number,
    string: tags.string,
    comment: tags.lineComment,
    invalid: tags.invalid,
  },
});

// Only the five palette colours are used, so token kinds differ by colour and by decoration.
const highlight = HighlightStyle.define([
  { tag: tags.keyword, color: "var(--c1)" },
  { tag: tags.processingInstruction, color: "var(--c1)", textDecoration: "underline", textUnderlineOffset: "0.2em" },
  { tag: tags.variableName, color: "var(--c0)" },
  { tag: tags.labelName, color: "var(--c0)" },
  { tag: tags.number, color: "var(--c1)" },
  { tag: tags.string, color: "var(--c1)" },
  { tag: tags.lineComment, color: "var(--c2)" },
  { tag: tags.invalid, color: "var(--c0)", textDecoration: "underline dotted var(--c1)" },
]);

const theme = EditorView.theme(
  {
    "&": {
      height: "100%",
      backgroundColor: "var(--c4)",
      color: "var(--c0)",
      fontSize: "var(--text)",
    },
    "&.cm-focused": { outline: "var(--px) solid var(--c2)" },
    ".cm-scroller": { fontFamily: "inherit", lineHeight: "1.2" },
    ".cm-content": { caretColor: "var(--c0)", padding: "calc(var(--px) * 3) 0" },
    ".cm-line": { padding: "0 calc(var(--px) * 4)" },
    // A block-wide caret reads as part of the pixel art; a 1 px line would not.
    ".cm-cursor, .cm-dropCursor": { borderLeft: "var(--px) solid var(--c0)" },
    "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, ::selection": {
      backgroundColor: "var(--c3)",
    },
    ".cm-selectionMatch": { backgroundColor: "var(--c3)" },
    ".cm-gutters": { backgroundColor: "var(--c3)", color: "var(--c2)", border: "none" },
    ".cm-lineNumbers .cm-gutterElement": { padding: "0 calc(var(--px) * 3) 0 calc(var(--px) * 4)" },
    ".cm-activeLineGutter": { backgroundColor: "var(--c2)", color: "var(--c4)" },
    ".cm-error-line": { backgroundColor: "var(--c3)", boxShadow: "inset var(--px) 0 0 var(--c1)" },
    ".cm-lintRange-error": {
      backgroundImage: "none",
      textDecoration: "underline dotted var(--c1)",
      textDecorationThickness: "var(--px)",
      textUnderlineOffset: "calc(var(--px) * 2)",
    },
    ".cm-lint-marker-error": {
      content: "none",
      width: "calc(var(--px) * 4)",
      height: "calc(var(--px) * 4)",
      margin: "calc(var(--px) * 2)",
      backgroundColor: "var(--c1)",
    },
    ".cm-breakpoint-gutter .cm-gutterElement": { cursor: "pointer", padding: "0 calc(var(--px) * 2)" },
    ".cm-breakpoint": {
      width: "calc(var(--px) * 4)",
      height: "calc(var(--px) * 4)",
      marginTop: "calc((1.2em - var(--px) * 4) / 2)",
      backgroundColor: "var(--c0)",
      boxShadow: "0 0 0 var(--px) var(--c4)",
    },
    ".cm-tooltip": { backgroundColor: "var(--c3)", color: "var(--c0)", border: "var(--px) solid var(--c4)" },
    ".cm-diagnostic": { padding: "calc(var(--px) * 2) calc(var(--px) * 4)" },
    ".cm-diagnostic-error": { borderLeft: "calc(var(--px) * 2) solid var(--c1)" },
  },
  { dark: true },
);

const setErrorLines = StateEffect.define();
const errorLineMark = Decoration.line({ class: "cm-error-line" });

// Error lines are kept as decorations so they follow the text while the player edits,
// until the next assembly replaces them.
const errorLines = StateField.define({
  create: () => Decoration.none,

  update(lines, tr) {
    lines = lines.map(tr.changes);

    for (const effect of tr.effects) {
      if (effect.is(setErrorLines)) {
        lines = Decoration.set(effect.value.map((pos) => errorLineMark.range(pos)), true);
      }
    }

    return lines;
  },

  provide: (field) => EditorView.decorations.from(field),
});

const toggleBreakpointAt = StateEffect.define({ map: (pos, mapping) => mapping.mapPos(pos) });
const clearBreakpoints = StateEffect.define();

const breakpointMarker = new (class extends GutterMarker {
  toDOM() {
    const dot = document.createElement("div");
    dot.className = "cm-breakpoint";

    return dot;
  }
})();

// Breakpoints are kept by line start, as a RangeSet so they move with the text. When an edit
// joins two lines a marker can land mid-line or on top of another, so the set is rebuilt on
// line starts without duplicates.
const breakpoints = StateField.define({
  create: () => RangeSet.empty,

  update(set, tr) {
    set = set.map(tr.changes);

    for (const effect of tr.effects) {
      if (effect.is(clearBreakpoints)) set = RangeSet.empty;
      if (!effect.is(toggleBreakpointAt)) continue;

      const from = tr.state.doc.lineAt(effect.value).from;
      let on = false;
      set.between(from, from, () => {
        on = true;
      });

      set = on ? set.update({ filter: (pos) => pos !== from }) : set.update({ add: [breakpointMarker.range(from)] });
    }

    if (!tr.docChanged) return set;

    const starts = new Set();
    for (let cursor = set.iter(); cursor.value; cursor.next()) starts.add(tr.state.doc.lineAt(cursor.from).from);

    return RangeSet.of([...starts].sort((a, b) => a - b).map((pos) => breakpointMarker.range(pos)));
  },
});

const toggleBreakpoint = (view, pos) => {
  view.dispatch({ effects: toggleBreakpointAt.of(pos) });
  return true;
};

const breakpointGutter = [
  breakpoints,
  gutter({
    class: "cm-breakpoint-gutter",
    markers: (view) => view.state.field(breakpoints),
    initialSpacer: () => breakpointMarker,
    domEventHandlers: { mousedown: (view, line) => toggleBreakpoint(view, line.from) },
  }),
];

export function createEditor(parent, { doc = "", onAssemble }) {
  const assemble = () => {
    onAssemble();
    return true;
  };

  const view = new EditorView({
    parent,
    state: EditorState.create({
      doc,
      extensions: [
        breakpointGutter,
        lintGutter(),
        lineNumbers(),
        highlightActiveLineGutter(),
        errorLines,
        history(),
        drawSelection(),
        highlightSelectionMatches(),
        language,
        syntaxHighlighting(highlight),
        theme,
        keymap.of([
          { key: "Mod-Enter", run: assemble },
          { key: "Mod-s", run: assemble, preventDefault: true },
          { key: "F9", run: (view) => toggleBreakpoint(view, view.state.selection.main.head) },
          indentWithTab,
          ...vscodeKeymap,
        ]),
        EditorView.contentAttributes.of({ "aria-label": "LC-3 assembly", spellcheck: "false", autocapitalize: "off" }),
      ],
    }),
  });

  return {
    view,

    get source() {
      return view.state.doc.toString();
    },

    // New text is a new program, so breakpoints from the old one would land on unrelated lines.
    set source(text) {
      view.dispatch({
        changes: { from: 0, to: view.state.doc.length, insert: text },
        effects: clearBreakpoints.of(null),
      });
      this.showErrors([]);
    },

    // errors are the assembler's {line, message} pairs; an empty list clears them.
    showErrors(errors) {
      const doc = view.state.doc;
      const lines = errors.filter((e) => e.line >= 1 && e.line <= doc.lines).map((e) => ({ ...e, at: doc.line(e.line) }));

      const diagnostics = lines.map(({ at, message }) => ({
        from: at.from,
        to: at.to,
        severity: "error",
        message,
      }));

      view.dispatch(setDiagnostics(view.state, diagnostics));
      view.dispatch({ effects: setErrorLines.of([...new Set(lines.map(({ at }) => at.from))]) });
    },

    // Line numbers with a breakpoint, ascending; the debugger maps them to addresses.
    breakpointLines() {
      const lines = [];
      for (let cursor = view.state.field(breakpoints).iter(); cursor.value; cursor.next()) {
        lines.push(view.state.doc.lineAt(cursor.from).number);
      }

      return lines;
    },

    goToLine(number) {
      const line = view.state.doc.line(Math.min(Math.max(number, 1), view.state.doc.lines));

      view.dispatch({
        selection: EditorSelection.cursor(line.from),
        effects: EditorView.scrollIntoView(line.from, { y: "center" }),
      });
      view.focus();
    },
  };
}
