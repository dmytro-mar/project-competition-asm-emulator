        .ORIG x3000
LOOP    GETC
        LD    R1, NEG_NL
        ADD   R1, R0, R1
        BRz   DONE
        LD    R1, NEG_A
        ADD   R1, R0, R1
        BRn   PRINT
        ADD   R1, R0, R1
        LD    R1, NEG_GAP
        ADD   R0, R0, R1
PRINT   OUT
        BRnzp LOOP
DONE    HALT
NEG_NL  .FILL #-10
NEG_A   .FILL #-97
NEG_GAP .FILL #-32
        .END
