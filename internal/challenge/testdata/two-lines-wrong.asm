        .ORIG x3000
        LEA   R0, FIRST
        PUTS
        LD    R0, SPACE
        OUT
        LEA   R0, SECOND
        PUTS
        HALT
SPACE   .FILL #32
FIRST   .STRINGZ "Hello,"
SECOND  .STRINGZ "World!"
        .END
