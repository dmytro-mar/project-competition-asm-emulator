; Every instruction form, with each offset at the ends of its range.
        .ORIG x3000
START   ADD   R1, R2, R3
        ADD   R7, R0, #15
        ADD   R0, R7, #-16
        add   r4, r5, x0F
        AND   R1, R2, R3
        AND   R6, R6, #0
        AND   R2, R3, #-1
        NOT   R4, R5
        BR    START
        BRn   START
        BRz   NEXT
        BRp   NEXT
        BRnz  START
        BRnp  NEXT
        BRzp  START
        BRnzp NEXT
NEXT    JMP   R3
        RET
        JSR   SUB
        JSRR  R4
        LD    R0, DATA
        LDI   R6, DATA
        LDR   R2, R3, #-32
        LDR   R2, R3, #31
        LEA   R5, START
        ST    R1, DATA
        STI   R1, START
        STR   R7, R6, #5
        TRAP  x25
        TRAP  xFF
        TRAP  #0
        GETC
        OUT
        PUTS
        IN
        PUTSP
        HALT
SUB     RET
DATA    .FILL x1234
        .BLKW 200
FAR     .FILL FAR
        LD    R0, START
        BR    FAR
        .END
