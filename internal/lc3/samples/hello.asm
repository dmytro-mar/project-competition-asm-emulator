; Hello world: prints a greeting with PUTS.
        .ORIG x3000
        LEA   R0, MSG
        PUTS
        HALT
MSG     .STRINGZ "Hello, world!"
        .END
