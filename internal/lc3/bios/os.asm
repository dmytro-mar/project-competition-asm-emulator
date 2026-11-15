; ASM Simulator OS: the trap routines user programs call with TRAP.
;
; Every routine keeps R1-R6. R0 is kept too, except where it carries the result (GETC, IN).
; R7 holds the return address, which TRAP itself writes, so a caller that needs R7 saves it
; before trapping. HALT does not return.
;
; Routines that print share PUTC and PRINT through JSR, which overwrites R7, so they save
; their own return address first.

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
PC_WAIT LDI   R1, A_DSR
        BRzp  PC_WAIT
        STI   R0, A_DDR
        LD    R1, PC_R1
        RET

A_KBSR  .FILL xFE00
A_KBDR  .FILL xFE02
A_DSR   .FILL xFE04
A_DDR   .FILL xFE06
A_MCR   .FILL xFFFE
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

IN_MSG  .STRINGZ "Input a character> "
BAD_MSG .STRINGZ "bad trap x"
        .END
