        .ORIG x3000
        LEA   R1, BUF
READ    GETC
        LD    R2, NEG_NL
        ADD   R2, R0, R2
        BRz   BACK
        STR   R0, R1, #0
        ADD   R1, R1, #1
        BRnzp READ
BACK    LEA   R2, BUF
        NOT   R2, R2
        ADD   R2, R2, #1
WRITE   ADD   R3, R1, R2
        BRz   DONE
        ADD   R1, R1, #-1
        LDR   R0, R1, #0
        OUT
        BRnzp WRITE
DONE    HALT
NEG_NL  .FILL #-10
BUF     .BLKW #30
        .END
