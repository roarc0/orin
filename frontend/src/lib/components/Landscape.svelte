<svg aria-hidden="true" viewBox="0 0 640 220" preserveAspectRatio="xMaxYMax slice" fill="currentColor">
  <defs>
    <linearGradient id="sun" x2="0" y2="1">
      <stop stop-color="#f6b580" />
      <stop offset="1" stop-color="#f9daab" stop-opacity=".45" />
    </linearGradient>
    <path id="pine" d="M0 0l-3 10 2-1-4 8 3-1-5 9 4-1-6 10 8-2v5h2v-5l8 2-6-10 4 1-5-9 3 1-4-8 2 1z" />
    <g id="grove">
      <use href="#pine" transform="translate(0 10) scale(.8)"/>
      <use href="#pine" transform="translate(8 14) scale(.65)"/>
      <use href="#pine" x="16"/>
      <use href="#pine" transform="translate(25 8) scale(.8)"/>
      <use href="#pine" transform="translate(31 15) scale(.6)"/>
      <use href="#pine" transform="translate(38 5) scale(.9)"/>
    </g>
  </defs>
  <circle cx="431" cy="82" r="44" fill="url(#sun)" />
  <path opacity=".10" d="M0 154L98 119 120 121 190 96 217 104 244 101 288 117 343 100 380 107 423 95 450 100 527 67 548 72 589 54 640 67V220H0Z"/>
  <path opacity=".14" d="M0 147L116 133 146 135 205 119 239 122 281 107 299 110 327 100 356 113 393 119 422 130 450 128 485 145 640 123V220H0Z"/>
  <path opacity=".21" d="M0 194L257 157 320 144 360 143 400 130 437 128 486 109 501 110 555 92 583 96 640 73V220H166Z"/>
  <path opacity=".26" d="M0 175Q84 134 153 145T280 152Q317 149 346 161T455 178L517 220H0Z"/>
  <g opacity=".28">
    {#each [0, 1, 2, 3, 4, 5, 6, 7] as i}
      <use href="#grove" transform="translate({410+i*32} {149-i*5 + (i%3)*3}) scale(.8)"/>
    {/each}
    <path d="M80 220Q233 175 326 176T470 171L640 141V220Z"/>
  </g>
  <g opacity=".65">
    {#each [0, 1, 2, 3, 4] as i}
      <use href="#grove" transform="translate({461+i*43} {181-i*10}) scale({1+i*.14})"/>
    {/each}
    <path d="M317 220Q425 206 464 209T640 178V220Z"/>
  </g>
  <path d="M304 56q6-1 10 4 1-6 8-8m19-8q4 0 7 3 1-4 6-5m-17 26q3 0 5 2 1-3 5-4" fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="1.6" opacity=".8"/>
</svg>

<style>
  svg {
    position: absolute;
    z-index: -1;
    inset: 0 0 0 auto;
    height: 100%;
    width: 60%;
    color: color-mix(in srgb, color-mix(in srgb, var(--color-primary) 55%, var(--color-secondary)) 40%, var(--color-base-content));
    mask-image: linear-gradient(90deg, transparent, black 62%);
  }
  @media (max-width: 760px) {
    svg { width: 70%; height: auto; top: auto; opacity: .7; }
  }
  @media (max-width: 540px) {
    svg {
      width: 100%;
      height: auto;
      opacity: .85;
      mask-image: linear-gradient(90deg, transparent 53%, black 88%);
    }
    circle { transform: translate(72px, -20px); }
  }
</style>
