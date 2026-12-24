package versifyr

// $versifyr:template=const Version = "{{ .version }}"$
const Version = "v0.0.21"

// $versifyr:template=const Sample = "{{ .sample }}"$
const Sample = "All those moments will be lost in time, like tears in rain"

// $versifyr:template=const ActualTimestamp = "{{ .version | replace "." "_" }}"$
const ActualTimestamp = "v0_0_21"

// $versifyr:template=const Compiled = "{{ .actualtimestamp }}"$
const Compiled = "2026-12-24 13:28:47"
