// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// The page reads its language from the document when its catalogue is
// loaded; under node there is no document, so a test that draws the
// page's words imports this first and reads them in English.

const g = globalThis as { document?: unknown };
g.document ??= { documentElement: { lang: "en" } };
