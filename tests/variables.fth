\ uc-forth Variable & Memory Tests
\ Uses T{ -> }T format (requires harness.fth)

RESET-TESTS

\ --- VARIABLE / @ / ! ---

VARIABLE V1
T{ 42 V1 ! V1 @ -> 42 }T
T{ 0 V1 ! V1 @ -> 0 }T
T{ -1 V1 ! V1 @ -> -1 }T

\ --- +! ---

VARIABLE V2
T{ 10 V2 ! 5 V2 +! V2 @ -> 15 }T
T{ -3 V2 +! V2 @ -> 12 }T

\ --- CONSTANT ---

99 CONSTANT C1
T{ C1 -> 99 }T

-1 CONSTANT MINUS-ONE
T{ MINUS-ONE -> -1 }T

\ --- HERE / ALLOT ---

T{ HERE 3 ALLOT HERE SWAP - -> 3 }T

\ --- Multiple Variables ---

VARIABLE A
VARIABLE B
VARIABLE C

T{ 1 A ! 2 B ! 3 C ! A @ B @ C @ + + -> 6 }T
T{ A @ B @ * C @ + -> 5 }T

\ --- Variable as Counter ---

VARIABLE CTR
: BUMP 1 CTR +! ;
: RESET-CTR 0 CTR ! ;
T{ RESET-CTR BUMP BUMP BUMP CTR @ -> 3 }T

.RESULTS
