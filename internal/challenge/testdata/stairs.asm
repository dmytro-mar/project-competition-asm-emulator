        .ORIG x3000
        AND   R1, R1, #0
ROW     ADD   R1, R1, #1
        LD    R0, ZERO
        ADD   R3, R1, R0
        ADD   R2, R1, #0
DIGIT   ADD   R0, R3, #0
        OUT
        ADD   R2, R2, #-1
        BRp   DIGIT
        LD    R0, NL
        OUT
        ADD   R4, R1, #-5
        BRn   ROW
        HALT
ZERO    .FILL x30
NL      .FILL #10
        .END
