\ uc-forth Definition Tests — word definitions, IMMEDIATE, RECURSE
\ Uses T{ -> }T format (requires harness.fth)

RESET-TESTS

\ --- Basic Definitions ---

: ADD1 1 + ;
T{ 5 ADD1 -> 6 }T
T{ 0 ADD1 -> 1 }T
T{ -1 ADD1 -> 0 }T

: DOUBLE DUP + ;
T{ 5 DOUBLE -> 10 }T
T{ 0 DOUBLE -> 0 }T

: QUADRUPLE DOUBLE DOUBLE ;
T{ 3 QUADRUPLE -> 12 }T

: SQUARE DUP * ;
T{ 5 SQUARE -> 25 }T
T{ -3 SQUARE -> 9 }T
T{ 0 SQUARE -> 0 }T

: CUBE DUP DUP * * ;
T{ 3 CUBE -> 27 }T

\ --- Nested Definitions ---

: 2+1 2 + 1 + ;
T{ 10 2+1 -> 13 }T

: CALC DOUBLE 1+ ;
T{ 5 CALC -> 11 }T

\ --- Constants and Variables ---

42 CONSTANT ANSWER
T{ ANSWER -> 42 }T

0 CONSTANT ZERO
T{ ZERO -> 0 }T

VARIABLE COUNTER
T{ 10 COUNTER ! COUNTER @ -> 10 }T
T{ 1 COUNTER +! COUNTER @ -> 11 }T

VARIABLE X
VARIABLE Y
T{ 3 X ! 4 Y ! X @ Y @ + -> 7 }T

\ --- RECURSE ---

: FACTORIAL DUP 1 > IF DUP 1 - RECURSE * ELSE DROP 1 THEN ;
T{ 1 FACTORIAL -> 1 }T
T{ 5 FACTORIAL -> 120 }T
T{ 6 FACTORIAL -> 720 }T

\ --- Return Stack ---

: RS-TEST 5 >R R> ;
T{ RS-TEST -> 5 }T

.RESULTS
