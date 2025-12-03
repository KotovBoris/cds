# Usage

```bash
go run .
```

# Results

```
==================================================================================================
Description               |      Nodes |       Edges |         BruteForce |            Effective | Match
==================================================================================================
Cycle_5                   |    5 nodes |     5 edges | BF:    3 (  0.0000s) | Eff:    3 (  0.0000s) | ✓
Cycle_6                   |    6 nodes |     6 edges | BF:    4 (  0.0005s) | Eff:    4 (  0.0000s) | ✓
Cycle_7                   |    7 nodes |     7 edges | BF:    5 (  0.0000s) | Eff:    5 (  0.0005s) | ✓
Cycle_8                   |    8 nodes |     8 edges | BF:    6 (  0.0000s) | Eff:    6 (  0.0005s) | ✓
Cycle_9                   |    9 nodes |     9 edges | BF:    7 (  0.0000s) | Eff:    7 (  0.0014s) | ✓
Cycle_10                  |   10 nodes |    10 edges | BF:    8 (  0.0005s) | Eff:    8 (  0.0016s) | ✓
Cycle_12                  |   12 nodes |    12 edges | BF:   10 (  0.0026s) | Eff:   10 (  0.0032s) | ✓
Cycle_15                  |   15 nodes |    15 edges | BF:   13 (  0.0208s) | Eff:   13 (  0.0073s) | ✓
Cycle_17                  |   17 nodes |    17 edges | BF:   15 (  0.0829s) | Eff:   15 (  0.0115s) | ✓
Cycle_20                  |   20 nodes |    20 edges | BF:   18 (  0.7068s) | Eff:   18 (  0.0198s) | ✓
Cycle_21                  |   21 nodes |    21 edges | BF:   19 (  1.4222s) | Eff:   19 (  0.0242s) | ✓
Cycle_22                  |   22 nodes |    22 edges | BF:   20 (  3.6754s) | Eff:   20 (  0.0430s) | ✓
Cycle_23                  |   23 nodes |    23 edges | BF:   21 (  9.4643s) | Eff:   21 (  0.0508s) | ✓
Cycle_24                  |   24 nodes |    24 edges | BF:   22 ( 19.8648s) | Eff:   22 (  0.0585s) | ✓
Path_5                    |    5 nodes |     4 edges | BF:    3 (  0.0000s) | Eff:    3 (  0.0000s) | ✓
Path_6                    |    6 nodes |     5 edges | BF:    4 (  0.0000s) | Eff:    4 (  0.0000s) | ✓
Path_7                    |    7 nodes |     6 edges | BF:    5 (  0.0000s) | Eff:    5 (  0.0010s) | ✓
Path_8                    |    8 nodes |     7 edges | BF:    6 (  0.0000s) | Eff:    6 (  0.0010s) | ✓
Path_9                    |    9 nodes |     8 edges | BF:    7 (  0.0000s) | Eff:    7 (  0.0010s) | ✓
Path_10                   |   10 nodes |     9 edges | BF:    8 (  0.0013s) | Eff:    8 (  0.0016s) | ✓
Path_12                   |   12 nodes |    11 edges | BF:   10 (  0.0040s) | Eff:   10 (  0.0030s) | ✓
Path_15                   |   15 nodes |    14 edges | BF:   13 (  0.0383s) | Eff:   13 (  0.0061s) | ✓
Path_17                   |   17 nodes |    16 edges | BF:   15 (  0.1267s) | Eff:   15 (  0.0087s) | ✓
Path_20                   |   20 nodes |    19 edges | BF:   18 (  1.1309s) | Eff:   18 (  0.0145s) | ✓
Path_21                   |   21 nodes |    20 edges | BF:   19 (  2.2512s) | Eff:   19 (  0.0177s) | ✓
Path_22                   |   22 nodes |    21 edges | BF:   20 (  4.5335s) | Eff:   20 (  0.0201s) | ✓
Path_23                   |   23 nodes |    22 edges | BF:   21 (  9.2546s) | Eff:   21 (  0.0256s) | ✓
Path_24                   |   24 nodes |    23 edges | BF:   22 ( 18.6031s) | Eff:   22 (  0.0344s) | ✓
Grid_3x3                  |    9 nodes |    12 edges | BF:    3 (  0.0000s) | Eff:    3 (  0.0011s) | ✓
Grid_3x4                  |   12 nodes |    17 edges | BF:    4 (  0.0005s) | Eff:    4 (  0.0124s) | ✓
Grid_3x5                  |   15 nodes |    22 edges | BF:    5 (  0.0027s) | Eff:    5 (  0.0622s) | ✓
Grid_3x6                  |   18 nodes |    27 edges | BF:    6 (  0.0172s) | Eff:    6 (  0.1945s) | ✓
Grid_4x4                  |   16 nodes |    24 edges | BF:    7 (  0.0192s) | Eff:    7 (  0.0643s) | ✓
Grid_4x5                  |   20 nodes |    31 edges | BF:    9 (  0.2908s) | Eff:    9 (  0.5836s) | ✓
Grid_4x6                  |   24 nodes |    38 edges | BF:   10 (  3.3042s) | Eff:   10 (  3.7404s) | ✓
Grid_5x5                  |   25 nodes |    40 edges | BF:   11 ( 11.1559s) | Eff:   11 (  9.0833s) | ✓
Star_5                    |    5 nodes |     4 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Star_10                   |   10 nodes |     9 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Star_15                   |   15 nodes |    14 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Star_20                   |   20 nodes |    19 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Star_25                   |   25 nodes |    24 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Star_30                   |   30 nodes |    29 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_5                |    5 nodes |    10 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_6                |    6 nodes |    15 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_7                |    7 nodes |    21 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_8                |    8 nodes |    28 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_9                |    9 nodes |    36 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_10               |   10 nodes |    45 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_12               |   12 nodes |    66 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
Complete_15               |   15 nodes |   105 edges | BF:    1 (  0.0000s) | Eff:    1 (  0.0000s) | ✓
ER(10,0.2)                |   10 nodes |     8 edges | BF:  N/A (  0.0000s) | Eff:  N/A (  0.0000s) | —
ER(15,0.2)                |   15 nodes |    22 edges | BF:    6 (  0.0062s) | Eff:    6 (  0.0192s) | ✓
ER(20,0.2)                |   20 nodes |    44 edges | BF:    5 (  0.0168s) | Eff:    5 (  0.1290s) | ✓
ER(24,0.2)                |   24 nodes |    63 edges | BF:    5 (  0.0306s) | Eff:    5 (  3.2355s) | ✓
ER(5,0.3)                 |    5 nodes |     2 edges | BF:  N/A (  0.0000s) | Eff:  N/A (  0.0000s) | —
ER(6,0.3)                 |    6 nodes |     5 edges | BF:    3 (  0.0000s) | Eff:    3 (  0.0000s) | ✓
ER(7,0.3)                 |    7 nodes |     5 edges | BF:  N/A (  0.0000s) | Eff:  N/A (  0.0000s) | —
ER(8,0.3)                 |    8 nodes |     6 edges | BF:  N/A (  0.0000s) | Eff:  N/A (  0.0000s) | —
ER(9,0.3)                 |    9 nodes |     7 edges | BF:  N/A (  0.0000s) | Eff:  N/A (  0.0000s) | —
ER(10,0.3)                |   10 nodes |     8 edges | BF:  N/A (  0.0000s) | Eff:  N/A (  0.0000s) | —
ER(12,0.3)                |   12 nodes |    15 edges | BF:    6 (  0.0010s) | Eff:    6 (  0.0065s) | ✓
ER(15,0.3)                |   15 nodes |    30 edges | BF:    4 (  0.0010s) | Eff:    4 (  0.0358s) | ✓
ER(17,0.3)                |   17 nodes |    43 edges | BF:    4 (  0.0048s) | Eff:    4 (  0.0646s) | ✓
ER(20,0.3)                |   20 nodes |    59 edges | BF:    4 (  0.0030s) | Eff:    4 (  0.2630s) | ✓
ER(21,0.3)                |   21 nodes |    69 edges | BF:    4 (  0.0051s) | Eff:    4 (  0.3370s) | ✓
ER(22,0.3)                |   22 nodes |    74 edges | BF:    4 (  0.0055s) | Eff:    4 (  0.3851s) | ✓
ER(23,0.3)                |   23 nodes |    80 edges | BF:    4 (  0.0043s) | Eff:    4 (  1.1779s) | ✓
ER(24,0.3)                |   24 nodes |    87 edges | BF:    4 (  0.0154s) | Eff:    4 (  1.4774s) | ✓
ER(10,0.5)                |   10 nodes |    23 edges | BF:    2 (  0.0000s) | Eff:    2 (  0.0020s) | ✓
ER(15,0.5)                |   15 nodes |    55 edges | BF:    2 (  0.0000s) | Eff:    2 (  0.0208s) | ✓
ER(20,0.5)                |   20 nodes |   103 edges | BF:    3 (  0.0010s) | Eff:    3 (  0.1339s) | ✓
ER(24,0.5)                |   24 nodes |   150 edges | BF:    2 (  0.0000s) | Eff:    2 (  0.2764s) | ✓
ER(10,0.7)                |   10 nodes |    32 edges | BF:    2 (  0.0006s) | Eff:    2 (  0.0022s) | ✓
ER(15,0.7)                |   15 nodes |    73 edges | BF:    2 (  0.0000s) | Eff:    2 (  0.0321s) | ✓
ER(20,0.7)                |   20 nodes |   133 edges | BF:    2 (  0.0000s) | Eff:    2 (  0.1317s) | ✓
Tree_5                    |    5 nodes |     4 edges | BF:    2 (  0.0000s) | Eff:    2 (  0.0000s) | ✓
Tree_6                    |    6 nodes |     5 edges | BF:    3 (  0.0000s) | Eff:    3 (  0.0000s) | ✓
Tree_7                    |    7 nodes |     6 edges | BF:    3 (  0.0000s) | Eff:    3 (  0.0010s) | ✓
Tree_8                    |    8 nodes |     7 edges | BF:    4 (  0.0000s) | Eff:    4 (  0.0000s) | ✓
Tree_9                    |    9 nodes |     8 edges | BF:    5 (  0.0000s) | Eff:    5 (  0.0010s) | ✓
Tree_10                   |   10 nodes |     9 edges | BF:    5 (  0.0000s) | Eff:    5 (  0.0015s) | ✓
Tree_12                   |   12 nodes |    11 edges | BF:    6 (  0.0010s) | Eff:    6 (  0.0010s) | ✓
Tree_15                   |   15 nodes |    14 edges | BF:    8 (  0.0165s) | Eff:    8 (  0.0035s) | ✓
Tree_17                   |   17 nodes |    16 edges | BF:    9 (  0.0787s) | Eff:    9 (  0.0065s) | ✓
Tree_20                   |   20 nodes |    19 edges | BF:   12 (  0.9267s) | Eff:   12 (  0.0105s) | ✓
Tree_21                   |   21 nodes |    20 edges | BF:   12 (  1.6225s) | Eff:   12 (  0.0120s) | ✓
Tree_22                   |   22 nodes |    21 edges | BF:   13 (  3.6084s) | Eff:   13 (  0.0146s) | ✓
Tree_23                   |   23 nodes |    22 edges | BF:   14 (  8.8409s) | Eff:   14 (  0.0345s) | ✓
Tree_24                   |   24 nodes |    23 edges | BF:   14 ( 14.9460s) | Eff:   14 (  0.0348s) | ✓
```