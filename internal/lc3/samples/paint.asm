; Keyboard paint: moves a pen with W, A, S and D, reading the keyboard registers directly, and
; draws its trail. C asks for a colour with GETC; Q quits. Type into the Keyboard field.
; Text printed after the first pixel shows in the OS's popup, which the next key closes.
        .ORIG x3000
        LD    R4, START_X     ; R4 = x, R5 = y, R6 = colour
        LD    R5, START_Y
        LD    R6, COLOURS
        ADD   R0, R4, #0
        ADD   R1, R5, #0
        ADD   R2, R6, #0
        DRAW_PIXEL
        LEA   R0, HELP
        PUTS
        BRnzp POLL
DRAW    ADD   R0, R4, #0
        ADD   R1, R5, #0
        ADD   R2, R6, #0
        DRAW_PIXEL
POLL    LDI   R3, A_KBSR      ; bit 15 is set once a key is waiting
        BRzp  POLL
        LDI   R0, A_KBDR      ; reading the key takes it
        LD    R1, KEY_W
        ADD   R1, R0, R1
        BRz   UP
        LD    R1, KEY_S
        ADD   R1, R0, R1
        BRz   DOWN
        LD    R1, KEY_A
        ADD   R1, R0, R1
        BRz   LEFT
        LD    R1, KEY_D
        ADD   R1, R0, R1
        BRz   RIGHT
        LD    R1, KEY_C
        ADD   R1, R0, R1
        BRz   COLOUR
        LD    R1, KEY_Q
        ADD   R1, R0, R1
        BRnp  POLL            ; any other key is ignored
        LEA   R0, BYE
        PUTS
        HALT

; Each move stays on the screen: a step past an edge is taken back.
UP      ADD   R5, R5, #-1
        BRzp  DRAW
        ADD   R5, R5, #1
        BRnzp DRAW
DOWN    ADD   R5, R5, #1
        LD    R1, NEG_H
        ADD   R1, R5, R1
        BRn   DRAW
        ADD   R5, R5, #-1
        BRnzp DRAW
LEFT    ADD   R4, R4, #-1
        BRzp  DRAW
        ADD   R4, R4, #1
        BRnzp DRAW
RIGHT   ADD   R4, R4, #1
        LD    R1, NEG_W
        ADD   R1, R4, R1
        BRn   DRAW
        ADD   R4, R4, #-1
        BRnzp DRAW

; Keys 1-4 pick a colour from the table; anything else keeps the current one. The answer is
; not echoed: printing it would open a new popup right after the key closed the question.
COLOUR  LEA   R0, ASK
        PUTS
        GETC                  ; waits for the next key, R0 = key
        LD    R1, KEY_1
        ADD   R1, R0, R1      ; R1 = index of the colour
        BRn   DRAW
        ADD   R2, R1, #-4
        BRzp  DRAW
        LEA   R2, COLOURS
        ADD   R2, R2, R1
        LDR   R6, R2, #0
        BRnzp DRAW

A_KBSR  .FILL xFE00
A_KBDR  .FILL xFE02
START_X .FILL #64
START_Y .FILL #62
NEG_W   .FILL #-128
NEG_H   .FILL #-124
KEY_W   .FILL #-119           ; minus the ASCII code of each key
KEY_S   .FILL #-115
KEY_A   .FILL #-97
KEY_D   .FILL #-100
KEY_C   .FILL #-99
KEY_Q   .FILL #-113
KEY_1   .FILL #-49
COLOURS .FILL x7FFF           ; white
        .FILL x7C00           ; red
        .FILL x03E0           ; green
        .FILL x7FE0           ; yellow
HELP    .STRINGZ "Keyboard paint\nwasd: move pen\nc: colour q: quit\n"
ASK     .STRINGZ "Colour 1-4?\n"
BYE     .STRINGZ "Bye."
        .END
