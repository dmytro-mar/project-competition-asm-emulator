; Sums a 5-element array into SUM, then loops at END.
        .ORIG x3000
        LEA   R1, ARRAY
        LD    R2, COUNT
        AND   R0, R0, #0
LOOP    LDR   R3, R1, #0
        ADD   R0, R0, R3
        ADD   R1, R1, #1
        ADD   R2, R2, #-1
        BRp   LOOP
        ST    R0, SUM
END     BRnzp END
COUNT   .FILL #5
SUM     .FILL #0
ARRAY   .FILL #3
        .FILL #7
        .FILL #-2
        .FILL #10
        .FILL #100
        .END
