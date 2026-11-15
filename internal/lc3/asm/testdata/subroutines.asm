; Prints a countdown with a subroutine that saves registers in memory.
        .ORIG x3000
        LD    R1, TEN
LOOP    JSR   PRINT
        ADD   R1, R1, #-1
        BRzp  LOOP
        LEA   R0, BYE
        PUTS
        HALT

PRINT   ST    R0, SAVE0
        ST    R7, SAVE7
        LD    R0, ZERO
        ADD   R0, R0, R1
        OUT
        LD    R0, NL
        OUT
        LD    R0, SAVE0
        LD    R7, SAVE7
        RET

TEN     .FILL #9
ZERO    .FILL x30
NL      .FILL x0A
SAVE0   .BLKW 1
SAVE7   .BLKW 1
BYE     .STRINGZ "Liftoff!"
        .END
