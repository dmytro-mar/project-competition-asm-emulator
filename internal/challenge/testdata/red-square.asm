        .ORIG x3000
        LD    R2, RED
        LD    R1, TOP
        LD    R4, SIZE
ROW     LD    R0, LEFT
        LD    R5, SIZE
PIXEL   DRAW_PIXEL
        ADD   R0, R0, #1
        ADD   R5, R5, #-1
        BRp   PIXEL
        ADD   R1, R1, #1
        ADD   R4, R4, #-1
        BRp   ROW
        HALT
RED     .FILL x7C00
LEFT    .FILL #20
TOP     .FILL #30
SIZE    .FILL #10
        .END
