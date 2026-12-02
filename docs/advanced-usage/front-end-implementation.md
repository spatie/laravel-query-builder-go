---
title: Front-end implementation
weight: 6
---

To build query URLs on the front end, use `URLSearchParams` with bracketed filter and field names:

```js
const query = new URLSearchParams({
    'filter[name]': 'John',
    sort: '-score',
    include: 'posts',
})
```

The PHP package's URL-building conventions also work here. Existing tools include [elodo](https://www.npmjs.com/package/elodo), [vue-api-query](https://github.com/robsontenorio/vue-api-query), [cogent-js](https://www.npmjs.com/package/cogent-js) and [query-builder-ts](https://www.npmjs.com/package/@vortechron/query-builder-ts). They build requests, but do not automatically configure backend allowlists or provide Go-specific UI integrations.

Keep the server's parameter names, delimiter and allowlists in sync with your client. Use `fields` only for row endpoints built with `Select`, not for hydrated model or relationship responses.
