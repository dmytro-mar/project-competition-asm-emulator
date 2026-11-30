        .ORIG x3000
        LD    R2, NEG0
        GETC
        ADD   R1, R0, R2
        GETC
        ADD   R0, R0, R2
        ADD   R0, R0, R1
        LD    R2, POS0
        ADD   R0, R0, R2
        OUT
        HALT
NEG0    .FILL #-48
POS0    .FILL #48
        .END
