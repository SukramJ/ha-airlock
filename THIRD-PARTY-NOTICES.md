# Third-party notices

## The binaries

ha-airlock's two binaries are built from the Go standard library and
runtime (BSD-3-Clause) and from the modules in `vendor/`, each with its
licence beside it there: `golang.org/x/net`, `x/oauth2`, `x/sync`,
`x/sys`, `x/time` (BSD-3-Clause), `github.com/gorilla/websocket`
(BSD-2-Clause), `github.com/yosida95/uritemplate/v3` (BSD-3-Clause),
`github.com/modelcontextprotocol/go-sdk` (MIT and Apache-2.0, as its
licence file states), `github.com/google/jsonschema-go` (MIT),
`github.com/segmentio/asm` (MIT No Attribution) and
`github.com/segmentio/encoding` (MIT). The image carries every one of
these texts in `/app/LICENSES`, written by the Dockerfile from the
toolchain and `vendor/` at build time.

## The sidebar page

ha-airlock's binary embeds the sidebar page's application
(`internal/panel/dist/app.js`), built from `web/`. The bundle contains the
packages below and carries their licence comments at its end. Packages
that only build or check the page (esbuild, MIT; TypeScript, Apache-2.0)
do not reach the binary and are not listed.

## Lit

`lit` 3.3.3, `lit-html` 3.3.3, `lit-element` 4.2.2 and
`@lit/reactive-element` 2.1.2, from <https://github.com/lit/lit>.
BSD-3-Clause; the four packages ship the same licence text:

```
BSD 3-Clause License

Copyright (c) 2017 Google LLC. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its
   contributors may be used to endorse or promote products derived from
   this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## Material Design Icons

Four icons of `@mdi/js` 7.4.47, from
<https://github.com/Templarian/MaterialDesign-JS>, copied as SVG path
strings into `web/src/icons.ts` (not installed as a package):
`information-outline`, `alert-circle-outline` and
`checkbox-marked-circle-outline` (author Google) and `alert-outline`
(author Simran), per the package's `meta.json` of `@mdi/svg` 7.4.47. The
package ships this licence:

```
Pictogrammers Free License
--------------------------

This icon collection is released as free, open source, and GPL friendly by
the [Pictogrammers](http://pictogrammers.com/) icon group. You may use it
for commercial projects, open source projects, or anything really.

# Icons: Apache 2.0 (https://www.apache.org/licenses/LICENSE-2.0)
Some of the icons are redistributed under the Apache 2.0 license. All other
icons are either redistributed under their respective licenses or are
distributed under the Apache 2.0 license.

# Fonts: Apache 2.0 (https://www.apache.org/licenses/LICENSE-2.0)
All web and desktop fonts are distributed under the Apache 2.0 license. Web
and desktop fonts contain some icons that are redistributed under the Apache
2.0 license. All other icons are either redistributed under their respective
licenses or are distributed under the Apache 2.0 license.

# Code: MIT (https://opensource.org/licenses/MIT)
The MIT license applies to all non-font and non-icon files.
```

The icons are under the Apache License 2.0, the licence of ha-airlock
itself (`LICENSE`).
