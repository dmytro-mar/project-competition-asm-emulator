        .ORIG x3000
READ    GETC
        LD    R2, NEG_NL
        ADD   R2, R0, R2
        BRz   DONE
        OUT
        BRnzp READ
DONE    HALT
NEG_NL  .FILL #-10
        .END
