; Subroutines: computes 5! by calling MULTIPLY in a loop, then prints it.
; JSR puts the return address in R7, so a subroutine that calls another one, or a trap,
; saves R7 first.
        .ORIG x3000
        LD    R1, N           ; R1 counts down from n
        AND   R2, R2, #0
        ADD   R2, R2, #1      ; R2 = product so far
FACT    ADD   R3, R1, #0
        JSR   MULTIPLY        ; R2 = R2 * R1
        ADD   R1, R1, #-1
        BRp   FACT
        ST    R2, RESULT
        LEA   R0, MSG
        PUTS
        ADD   R3, R2, #0
        JSR   PRINT_NUM
        HALT

; R2 = R2 * R3 by repeated addition, for R3 >= 0. Keeps R3 and R4.
MULTIPLY ST   R3, M_R3
        ST    R4, M_R4
        AND   R4, R4, #0
        ADD   R3, R3, #0
        BRz   M_DONE
M_LOOP  ADD   R4, R4, R2
        ADD   R3, R3, #-1
        BRp   M_LOOP
M_DONE  ADD   R2, R4, #0
        LD    R3, M_R3
        LD    R4, M_R4
        RET

; Prints R3 (0-999) in decimal. Changes R0 and R3-R5.
PRINT_NUM ST  R7, P_R7
        LD    R4, NEG100
        JSR   DIGIT
        LD    R4, NEG10
        JSR   DIGIT
        LD    R4, NEG1
        JSR   DIGIT
        LD    R7, P_R7
        RET

; Prints how many times -R4 fits into R3, and keeps the rest in R3.
DIGIT   ST    R7, D_R7
        AND   R0, R0, #0
D_LOOP  ADD   R3, R3, R4
        BRn   D_UNDO
        ADD   R0, R0, #1
        BRnzp D_LOOP
D_UNDO  NOT   R5, R4
        ADD   R5, R5, #1
        ADD   R3, R3, R5
        LD    R5, ASCII_0
        ADD   R0, R0, R5
        OUT
        LD    R7, D_R7
        RET

N       .FILL #5
RESULT  .BLKW 1
NEG100  .FILL #-100
NEG10   .FILL #-10
NEG1    .FILL #-1
ASCII_0 .FILL x30
M_R3    .BLKW 1
M_R4    .BLKW 1
P_R7    .BLKW 1
D_R7    .BLKW 1
MSG     .STRINGZ "5! = "
        .END
