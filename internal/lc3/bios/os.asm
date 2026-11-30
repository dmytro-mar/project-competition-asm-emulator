; ASM Simulator OS: the trap routines user programs call with TRAP.
;
; Every routine keeps R1-R6. R0 is kept too, except where it carries the result (GETC, IN).
; R7 holds the return address, which TRAP itself writes, so a caller that needs R7 saves it
; before trapping. HALT does not return.
;
; Routines that print share PUTC and PRINT through JSR, which overwrites R7, so they save
; their own return address first.
;
; Once a program has drawn on the screen, printed text also goes into a popup at the bottom of
; the screen, so it does not cover the picture. The display draws the popup from character codes
; in its overlay; the OS only keeps the cursor and decides when the popup opens.

        .ORIG x0000

; Trap vector table, x00-xFF. The loader points every empty entry at BAD_TRAP.
        .BLKW x20
        .FILL T_GETC        ; x20
        .FILL T_OUT         ; x21
        .FILL T_PUTS        ; x22
        .FILL T_IN          ; x23
        .FILL T_PUTSP       ; x24
        .FILL T_HALT        ; x25
        .FILL T_DRAW        ; x26 DRAW_PIXEL
        .BLKW xD9

; GETC: waits for a key and returns it in R0, without echoing it.
T_GETC  LDI   R0, A_KBSR
        BRzp  T_GETC
        LDI   R0, A_KBDR
        RET

; OUT: prints the character in R0.
T_OUT   ST    R7, OUT_R7
        JSR   PUTC
        LD    R7, OUT_R7
        RET

; PUTS: prints the string at R0, one character per word, up to a zero word.
T_PUTS  ST    R7, PS_R7
        JSR   PRINT
        LD    R7, PS_R7
        RET

; IN: prints a prompt, waits for a key, echoes it and returns it in R0.
T_IN    ST    R7, IN_R7
        LEA   R0, IN_MSG
        JSR   PRINT
IN_WAIT LDI   R0, A_KBSR
        BRzp  IN_WAIT
        LDI   R0, A_KBDR
        JSR   PUTC
        ST    R0, IN_R0
        LD    R0, NEWLINE
        JSR   PUTC
        LD    R0, IN_R0
        LD    R7, IN_R7
        RET

; PUTSP: prints the string at R0 packed two characters per word, low byte first, up to a
; zero word or a zero high byte.
T_PUTSP ST    R0, SP_R0
        ST    R1, SP_R1
        ST    R2, SP_R2
        ST    R3, SP_R3
        ST    R4, SP_R4
        ST    R7, SP_R7
        ADD   R1, R0, #0
SP_NEXT LDR   R2, R1, #0
        BRz   SP_DONE
        LD    R3, LOW_BYTE
        AND   R0, R2, R3
        JSR   PUTC
; The LC-3 has no right shift, so the high byte is rebuilt bit by bit: R3 walks the source
; bits x0100-x8000 while R4 walks the matching result bits x01-x80.
        AND   R0, R0, #0
        LD    R3, BIT8
        AND   R4, R4, #0
        ADD   R4, R4, #1
SP_BIT  AND   R7, R2, R3
        BRz   SP_SKIP
        ADD   R0, R0, R4
SP_SKIP ADD   R4, R4, R4
        ADD   R3, R3, R3
        BRnp  SP_BIT
        ADD   R0, R0, #0
        BRz   SP_DONE
        JSR   PUTC
        ADD   R1, R1, #1
        BRnzp SP_NEXT
SP_DONE LD    R0, SP_R0
        LD    R1, SP_R1
        LD    R2, SP_R2
        LD    R3, SP_R3
        LD    R4, SP_R4
        LD    R7, SP_R7
        RET

; HALT: ends the line and stops the clock. Only R0 is used, so the other registers still
; show the program's final values.
T_HALT  LD    R0, NEWLINE
        JSR   PUTC
        AND   R0, R0, #0
        STI   R0, A_MCR
        BRnzp T_HALT

; DRAW_PIXEL: sets the pixel at x = R0, y = R1 to the colour in R2. Pixels outside the
; 128x124 screen are ignored.
T_DRAW  ST    R3, DR_R3
        ST    R4, DR_R4
        ADD   R0, R0, #0
        BRn   DR_DONE
        LD    R3, NEG_W
        ADD   R3, R0, R3
        BRzp  DR_DONE
        ADD   R1, R1, #0
        BRn   DR_DONE
        LD    R3, NEG_H
        ADD   R3, R1, R3
        BRzp  DR_DONE
; y * 128 by doubling seven times, for lack of a multiply or shift instruction.
        ADD   R3, R1, #0
        AND   R4, R4, #0
        ADD   R4, R4, #7
DR_SHL  ADD   R3, R3, R3
        ADD   R4, R4, #-1
        BRp   DR_SHL
        ADD   R3, R3, R0
        LD    R4, VIDEO
        ADD   R3, R3, R4
        STR   R2, R3, #0
DR_DONE LD    R3, DR_R3
        LD    R4, DR_R4
        RET

; Reached through any vector without a routine: reports the vector number and halts.
BAD_TRAP LDR  R1, R7, #-1
        LEA   R0, BAD_MSG
        JSR   PRINT
        LD    R2, LOW_BYTE
        AND   R1, R1, R2
        AND   R0, R0, #0
BAD_HI  ADD   R1, R1, #-16
        BRn   BAD_LO
        ADD   R0, R0, #1
        BRnzp BAD_HI
BAD_LO  ADD   R1, R1, #15
        ADD   R1, R1, #1
        JSR   HEXDIG
        ADD   R0, R1, #0
        JSR   HEXDIG
        BRnzp T_HALT

; Prints R0 as one hex digit, 0-F.
HEXDIG  ST    R7, HD_R7
        ST    R0, HD_R0
        ST    R1, HD_R1
        ADD   R1, R0, #-10
        BRzp  HD_LET
        LD    R1, ASCII_0
        BRnzp HD_OUT
HD_LET  LD    R1, ASCII_A10
HD_OUT  ADD   R0, R0, R1
        JSR   PUTC
        LD    R0, HD_R0
        LD    R1, HD_R1
        LD    R7, HD_R7
        RET

; Prints the string at R0. Keeps every register except R7.
PRINT   ST    R7, PR_R7
        ST    R0, PR_R0
        ST    R1, PR_R1
        ADD   R1, R0, #0
PR_NEXT LDR   R0, R1, #0
        BRz   PR_DONE
        JSR   PUTC
        ADD   R1, R1, #1
        BRnzp PR_NEXT
PR_DONE LD    R0, PR_R0
        LD    R1, PR_R1
        LD    R7, PR_R7
        RET

; Prints the character in R0 once the display is ready. Keeps every register except R7.
PUTC    ST    R1, PC_R1
        ST    R7, PC_R7
PC_WAIT LDI   R1, A_DSR
        BRzp  PC_WAIT
        STI   R0, A_DDR
        LDI   R1, A_VDSR
        ADD   R1, R1, R1      ; the "drawn" bit 14 becomes the sign bit
        BRzp  PC_DONE
        JSR   POPUP
PC_DONE LD    R1, PC_R1
        LD    R7, PC_R7
        RET

A_KBSR  .FILL xFE00
A_KBDR  .FILL xFE02
A_DSR   .FILL xFE04
A_DDR   .FILL xFE06
A_MCR   .FILL xFFFE
A_VDSR  .FILL xFE0A
VIDEO   .FILL xC000
NEG_W   .FILL #-128
NEG_H   .FILL #-124
LOW_BYTE .FILL x00FF
BIT8    .FILL x0100
NEWLINE .FILL x000A
ASCII_0 .FILL x0030
ASCII_A10 .FILL x0037

OUT_R7  .BLKW 1
PS_R7   .BLKW 1
IN_R0   .BLKW 1
IN_R7   .BLKW 1
SP_R0   .BLKW 1
SP_R1   .BLKW 1
SP_R2   .BLKW 1
SP_R3   .BLKW 1
SP_R4   .BLKW 1
SP_R7   .BLKW 1
DR_R3   .BLKW 1
DR_R4   .BLKW 1
HD_R0   .BLKW 1
HD_R1   .BLKW 1
HD_R7   .BLKW 1
PR_R0   .BLKW 1
PR_R1   .BLKW 1
PR_R7   .BLKW 1
PC_R1   .BLKW 1
PC_R7   .BLKW 1

IN_MSG  .STRINGZ "Input a character> "
BAD_MSG .STRINGZ "bad trap x"

; The popup code sits last: the routines above reach their strings and constants PC-relatively,
; which only spans 256 words.

; Writes the character in R0 into the popup, opening a fresh one if the program closed the last
; one by taking a key. Keeps every register except R7.
POPUP   ST    R0, PO_R0
        ST    R1, PO_R1
        ST    R2, PO_R2
        ST    R3, PO_R3
        ST    R7, PO_R7
        LDI   R1, A_OVCR
        BRn   PO_OPEN
        LD    R1, OVERLAY
        LD    R2, OV_SIZE
        AND   R3, R3, #0
PO_CLR  STR   R3, R1, #0
        ADD   R1, R1, #1
        ADD   R2, R2, #-1
        BRp   PO_CLR
        ST    R3, CUR_COL
        ST    R3, CUR_ROW
        ST    R3, PEND_NL
        LD    R1, OV_ON
        STI   R1, A_OVCR
; A newline only takes effect at the next character, so text ending in one does not leave the
; last line empty or scroll the box for nothing.
PO_OPEN ADD   R1, R0, #-10
        BRnp  PO_CHAR
        LD    R1, PEND_NL
        BRz   PO_NL
        JSR   NEXTLN
PO_NL   AND   R1, R1, #0
        ADD   R1, R1, #1
        ST    R1, PEND_NL
        BRnzp PO_DONE
PO_CHAR LD    R1, PEND_NL
        BRnp  PO_ADV
        LD    R1, CUR_COL
        LD    R2, NEG_COLS
        ADD   R1, R1, R2
        BRn   PO_PUT
PO_ADV  JSR   NEXTLN
PO_PUT  LEA   R2, ROW_AT
        LD    R1, CUR_ROW
        ADD   R2, R2, R1
        LDR   R2, R2, #0
        LD    R1, CUR_COL
        ADD   R2, R2, R1
        STR   R0, R2, #0
        ADD   R1, R1, #1
        ST    R1, CUR_COL
PO_DONE LD    R0, PO_R0
        LD    R1, PO_R1
        LD    R2, PO_R2
        LD    R3, PO_R3
        LD    R7, PO_R7
        RET

; Moves the popup's cursor to the start of the next line, scrolling the text up a line when the
; box is full. Uses R1-R3, which POPUP saves.
NEXTLN  AND   R1, R1, #0
        ST    R1, CUR_COL
        ST    R1, PEND_NL
        LD    R1, CUR_ROW
        ADD   R1, R1, #1
        ADD   R2, R1, #-4
        BRn   NL_SET
        LD    R1, OVERLAY
        LD    R2, OV_KEEP
NL_COPY LDR   R3, R1, #30
        STR   R3, R1, #0
        ADD   R1, R1, #1
        ADD   R2, R2, #-1
        BRp   NL_COPY
        AND   R3, R3, #0
        ADD   R2, R2, #15
        ADD   R2, R2, #15
NL_CLR  STR   R3, R1, #0
        ADD   R1, R1, #1
        ADD   R2, R2, #-1
        BRp   NL_CLR
        ADD   R1, R3, #3
NL_SET  ST    R1, CUR_ROW
        RET

A_OVCR  .FILL xFE08
OVERLAY .FILL xFE10
OV_ON   .FILL xC000       ; shown, and hidden again when the program takes a key
OV_SIZE .FILL #120        ; 4 lines of 30 characters
OV_KEEP .FILL #90         ; the lines that stay when the box scrolls
NEG_COLS .FILL #-30
ROW_AT  .FILL xFE10       ; where each popup line starts
        .FILL xFE2E
        .FILL xFE4C
        .FILL xFE6A

PO_R0   .BLKW 1
PO_R1   .BLKW 1
PO_R2   .BLKW 1
PO_R3   .BLKW 1
PO_R7   .BLKW 1
CUR_ROW .BLKW 1
CUR_COL .BLKW 1
PEND_NL .BLKW 1
        .END
