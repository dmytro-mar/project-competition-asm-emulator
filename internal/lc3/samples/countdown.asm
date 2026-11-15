; Countdown: prints the digits 9 to 0 with a loop, then lifts off.
        .ORIG x3000
        LD    R1, START       ; R1 counts down
        LD    R2, ASCII_0
LOOP    ADD   R0, R1, R2      ; digit to character
        OUT
        LD    R0, SPACE
        OUT
        ADD   R1, R1, #-1
        BRzp  LOOP
        LEA   R0, LIFTOFF
        PUTS
        HALT
START   .FILL #9
ASCII_0 .FILL x30
SPACE   .FILL x20
LIFTOFF .STRINGZ "Liftoff!"
        .END
