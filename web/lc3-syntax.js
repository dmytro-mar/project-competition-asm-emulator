// LC-3 assembly tokenizer for CodeMirror's StreamLanguage. It follows the assembler's lexer
// (internal/lc3/asm/lexer.go), so what is highlighted as a number or a label is what the
// assembler will read as one. It has no imports, so it can be tested without a DOM.

const INSTRUCTIONS = new Set([
  "ADD", "AND", "NOT", "JMP", "RET", "JSR", "JSRR", "LD", "LDI", "LDR", "LEA", "ST", "STI", "STR",
  "TRAP", "RTI", "GETC", "OUT", "PUTS", "IN", "PUTSP", "HALT", "DRAW_PIXEL",
]);

const DIRECTIVES = new Set([".ORIG", ".FILL", ".BLKW", ".STRINGZ", ".END"]);

const WORD = /^[A-Za-z_.][A-Za-z0-9_]*/;
const DECIMAL = /^#?-?[0-9]+/;

function isBranch(upper) {
  if (!/^BR[NZP]{0,3}$/.test(upper)) return false;

  const flags = upper.slice(2);
  return new Set(flags).size === flags.length;
}

function classify(word) {
  const upper = word.toUpperCase();

  if (word.startsWith(".")) return DIRECTIVES.has(upper) ? "directive" : "invalid";
  // As in lc3as, a word made of x and hex digits is always a number, never a label.
  if (/^X[0-9A-F]+$/.test(upper)) return "number";
  if (/^R[0-7]$/.test(upper)) return "register";
  if (INSTRUCTIONS.has(upper) || isBranch(upper)) return "instruction";

  return "label";
}

function string(stream) {
  stream.next();

  while (!stream.eol()) {
    const ch = stream.next();

    if (ch === "\\") stream.next();
    else if (ch === '"') return "string";
  }

  return "invalid";
}

export const lc3 = {
  name: "lc3",

  startState: () => ({}),

  token(stream) {
    if (stream.eatSpace()) return null;

    const ch = stream.peek();

    if (ch === ";") {
      stream.skipToEnd();
      return "comment";
    }

    if (ch === '"') return string(stream);

    if (ch === ",") {
      stream.next();
      return null;
    }

    if (stream.match(DECIMAL)) return "number";

    const word = stream.match(WORD);
    if (word) return classify(word[0]);

    stream.next();
    return "invalid";
  },

  languageData: {
    commentTokens: { line: ";" },
  },
};
