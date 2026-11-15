; Drawing: outlines the 128x124 screen and draws a diagonal with DRAW_PIXEL
; (R0 = x, R1 = y, R2 = colour).
        .ORIG x3000
        LD    R2, WHITE
        LD    R0, LAST_X      ; top and bottom rows, x from 127 down to 0
ROWS    AND   R1, R1, #0
        DRAW_PIXEL
        LD    R1, LAST_Y
        DRAW_PIXEL
        ADD   R0, R0, #-1
        BRzp  ROWS
        LD    R1, LAST_Y      ; left and right columns, y from 123 down to 0
COLS    AND   R0, R0, #0
        DRAW_PIXEL
        LD    R0, LAST_X
        DRAW_PIXEL
        ADD   R1, R1, #-1
        BRzp  COLS
        LD    R2, RED
        LD    R0, LAST_Y      ; diagonal from the top-left corner, x = y
DIAG    ADD   R1, R0, #0
        DRAW_PIXEL
        ADD   R0, R0, #-1
        BRzp  DIAG
        LEA   R0, DONE
        PUTS
        HALT
WHITE   .FILL x7FFF
RED     .FILL x7C00
LAST_X  .FILL #127
LAST_Y  .FILL #123
DONE    .STRINGZ "Drawn."
        .END
