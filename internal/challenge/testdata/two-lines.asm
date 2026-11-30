        .ORIG x3000
        LEA   R0, FIRST
        PUTS
        LD    R0, NL
        OUT
        LEA   R0, SECOND
        PUTS
        HALT
NL      .FILL #10
FIRST   .STRINGZ "Hello,"
SECOND  .STRINGZ "World!"
        .END
