; Bouncing ball: draws walls straight into video memory, then moves a ball that reads the pixels
; around it and bounces off anything lit. Q stops it. Runs best at 1 MHz.
; The help is printed after the walls, so it shows in the OS's popup, which any key closes. The
; popup lies over the picture without being part of video memory, so the ball never bumps into it.
        .ORIG x3000
        LEA   R6, WALLS       ; each wall is x, y, width, height; a negative x ends the list
NEXT    LDR   R0, R6, #0
        BRn   HELPME
        LDR   R1, R6, #1
        LDR   R2, R6, #2
        LDR   R3, R6, #3
        JSR   FILL
        ADD   R6, R6, #4
        BRnzp NEXT
HELPME  LEA   R0, HELP
        PUTS

; Every new position is checked before the ball goes there, so it never paints over a wall.
MOVE    LD    R0, BX
        LD    R1, BY
        JSR   ADDR
        AND   R2, R2, #0
        STR   R2, R4, #0      ; erase the ball where it is
        ADD   R5, R0, #0      ; R5, R6 = where it goes next
        ADD   R6, R1, #0
        LD    R2, DX          ; is the pixel beside it lit?
        ADD   R0, R0, R2
        JSR   ADDR
        LDR   R3, R4, #0
        BRnp  FLIPX
        ADD   R5, R0, #0
        BRnzp VERT
FLIPX   NOT   R2, R2
        ADD   R2, R2, #1
        ST    R2, DX
VERT    LD    R0, BX          ; is the pixel above or below it lit?
        LD    R2, DY
        ADD   R1, R1, R2
        JSR   ADDR
        LDR   R3, R4, #0
        BRnp  FLIPY
        ADD   R6, R1, #0
        BRnzp CORNER
FLIPY   NOT   R2, R2
        ADD   R2, R2, #1
        ST    R2, DY
CORNER  ADD   R0, R5, #0      ; moving diagonally into a corner that neither check saw
        ADD   R1, R6, #0
        JSR   ADDR
        LDR   R3, R4, #0
        BRz   PLACE
        LD    R2, DX
        NOT   R2, R2
        ADD   R2, R2, #1
        ST    R2, DX
        LD    R2, DY
        NOT   R2, R2
        ADD   R2, R2, #1
        ST    R2, DY
        LD    R5, BX
        LD    R6, BY
PLACE   ST    R5, BX
        ST    R6, BY
        ADD   R0, R5, #0
        ADD   R1, R6, #0
        JSR   ADDR
        LD    R2, BALL
        STR   R2, R4, #0

; The keyboard is checked once per move, with drawing in between, so the machine sees a running
; animation rather than a program that only waits for a key.
        LDI   R2, A_KBSR
        BRzp  PAUSE
        LDI   R2, A_KBDR      ; taking the key closes the popup
        LD    R3, KEY_Q
        ADD   R2, R2, R3
        BRz   QUIT
PAUSE   LD    R3, DELAY
WAIT    ADD   R3, R3, #-1
        BRp   WAIT
        BRnzp MOVE
QUIT    LEA   R0, BYE
        PUTS
        HALT

; ADDR: R4 = the video memory address of pixel x = R0, y = R1, that is xC000 + y * 128 + x.
ADDR    ADD   R4, R1, R1
        ADD   R4, R4, R4
        ADD   R4, R4, R4
        ADD   R4, R4, R4
        ADD   R4, R4, R4
        ADD   R4, R4, R4
        ADD   R4, R4, R4
        ADD   R4, R4, R0
        ST    R3, AD_R3
        LD    R3, VIDEO
        ADD   R4, R4, R3
        LD    R3, AD_R3
        RET

; FILL: paints the rectangle R2 wide and R3 high whose top-left pixel is x = R0, y = R1.
; Keeps R0, R5 and R6.
FILL    ST    R7, FI_R7
        ST    R5, FI_R5
        ST    R6, FI_R6
        LD    R6, WALL
FROW    JSR   ADDR            ; R4 = the row's first pixel
        ADD   R5, R2, #0
FPIX    STR   R6, R4, #0
        ADD   R4, R4, #1
        ADD   R5, R5, #-1
        BRp   FPIX
        ADD   R1, R1, #1
        ADD   R3, R3, #-1
        BRp   FROW
        LD    R5, FI_R5
        LD    R6, FI_R6
        LD    R7, FI_R7
        RET

BX      .FILL #10             ; the ball: position and direction
BY      .FILL #60
DX      .FILL #1
DY      .FILL #-1
BALL    .FILL x7FE0           ; yellow
WALL    .FILL x7FFF           ; white
DELAY   .FILL #7000           ; about 60 moves a second at 1 MHz
VIDEO   .FILL xC000
A_KBSR  .FILL xFE00
A_KBDR  .FILL xFE02
KEY_Q   .FILL #-113
AD_R3   .BLKW 1
FI_R5   .BLKW 1
FI_R6   .BLKW 1
FI_R7   .BLKW 1
WALLS   .FILL #0              ; the screen's edges
        .FILL #0
        .FILL #128
        .FILL #1
        .FILL #0
        .FILL #123
        .FILL #128
        .FILL #1
        .FILL #0
        .FILL #0
        .FILL #1
        .FILL #124
        .FILL #127
        .FILL #0
        .FILL #1
        .FILL #124
        .FILL #32             ; a bar, a post and a block to bounce off
        .FILL #40
        .FILL #40
        .FILL #4
        .FILL #90
        .FILL #70
        .FILL #4
        .FILL #40
        .FILL #20
        .FILL #90
        .FILL #12
        .FILL #12
        .FILL #-1
HELP    .STRINGZ "Bouncing ball\nany key: close this\nq: stop\n"
BYE     .STRINGZ "Stopped."
        .END
