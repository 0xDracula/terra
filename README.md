# terra

trying bubble tea, and learning some math along the way

![terra](.github/screenshot.png)

## running

```
go run github.com/0xDracula/terra/cmd/terra@latest
```

generating worlds with seeds

```
go run ./cmd/terra       # today's date
go run ./cmd/terra --seed 42      # specific one
```

## the math

The height of each pixel is built from these steps.

| | what it does | formula |
|---|---|---|
| lerp | blends from a to b as t goes from 0 to 1. | $a + (b-a)\,t$ |
| smoothstep | Eases t so each blend starts and ends slowly. | $t^2(3-2t)$ |
| noise | Puts a random value on each grid corner, then blends the four corners around each point. |  |
| fbm | Adds several layers of noise, each with double the frequency and half the amplitude. | $\sum_i \frac{n(2^i x)}{2^{i+1}}$ |
| ridges | Folds noise around 0.5 to make sharp ridges. | $1-\lvert 2n-1\rvert$ |
| shaping | Scales heights to 0–1, then raises them to a power so low ground stays flat. | $h^{1.25}$ |
| normal | Estimates which way the ground slopes from the neighbouring heights. | $\frac{h_r - h_l}{2}$ |
| light | Takes the dot product of the surface normal and the sun direction. | $\max(0,\ n \cdot s)$ |
