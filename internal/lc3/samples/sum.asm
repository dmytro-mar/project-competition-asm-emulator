; Array sum: adds up an array with a loop and prints the total.
        .ORIG x3000
        LEA   R1, ARRAY       ; R1 walks the array
        LD    R2, COUNT       ; R2 = elements left
        AND   R3, R3, #0      ; R3 = total
LOOP    LDR   R4, R1, #0
        ADD   R3, R3, R4
        ADD   R1, R1, #1
        ADD   R2, R2, #-1
        BRp   LOOP
        ST    R3, SUM
        LEA   R0, MSG
        PUTS
        LD    R4, NEG100      ; prints R3 digit by digit
        JSR   DIGIT
        LD    R4, NEG10
        JSR   DIGIT
        LD    R4, NEG1
        JSR   DIGIT
        HALT

; Prints how many times -R4 fits into R3, and keeps the rest in R3.
; OUT is a TRAP, which overwrites R7, so the return address is saved first.
DIGIT   ST    R7, SAVE_R7
        AND   R0, R0, #0
D_LOOP  ADD   R3, R3, R4
        BRn   D_UNDO
        ADD   R0, R0, #1
        BRnzp D_LOOP
D_UNDO  NOT   R5, R4          ; adds back the subtraction that went below zero
        ADD   R5, R5, #1
        ADD   R3, R3, R5
        LD    R5, ASCII_0
        ADD   R0, R0, R5
        OUT
        LD    R7, SAVE_R7
        RET

COUNT   .FILL #5
SUM     .FILL #0
ARRAY   .FILL #3
        .FILL #7
        .FILL #-2
        .FILL #10
        .FILL #100
NEG100  .FILL #-100
NEG10   .FILL #-10
NEG1    .FILL #-1
ASCII_0 .FILL x30
SAVE_R7 .BLKW 1
MSG     .STRINGZ "Sum: "
        .END
