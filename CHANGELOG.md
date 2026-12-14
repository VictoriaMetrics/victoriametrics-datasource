# Changelog

## tip

* FEATURE: support Grafana SQL Expressions on the results of range, instant and scalar queries. Disable query tracing for a query that an SQL Expression reads. See [pr #644](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/644). Thanks to @next0 for contributing.
  - **Note:** the datasource now returns query results in the same form as the Prometheus datasource. This changes some existing panels and alert rules:
    - the value field has the name of the metric instead of `Value` when the series has a metric name. After the `Labels to fields` transformation, use the metric name instead of `Value` in the transformations that follow.
    - an instant query gives single numbers to the `Math`, `Reduce` and `Resample` expressions. `Resample` on an instant query fails, and a time series panel with `Math` on an instant query shows no graph. Use a range query for these panels.
    - an expression sorts the series of an instant query by labels and does not keep the order of `sort_desc` or `topk`.
    - an alert notification from a `Classic condition` on a range query shows the metric name without labels in `metric`. The labels stay in `labels`.
    - the partial response warning does not show on a panel that has an expression.
    - an SQL Expression on a query with one series reads the columns `time` and `__value__` instead of `Time` and `Value`.

* BUGFIX: show the current value in the `Min step`, custom `Legend` and `Vector matches` fields of the query editor when the query changes outside of them, for example after the browser Back button in Explore. Previously, these fields kept showing the old value, and leaving such a field applied the old value to the query again. See [#624](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/624). Thanks to @artemSpb96 for contributing.

## v1.0.3

* BUGFIX: return a query error instead of crashing the backend when a sample value in the datasource response is not a string, for example a number or `null`.
* BUGFIX: stop writing the contents of the datasource response to the Grafana log when the response cannot be parsed.

## v1.0.2

* BUGFIX: use the selected time range for label and label value suggestions when `Use optimized labels API` is enabled, which is the default. Previously, these requests always covered the last 6 hours regardless of the time picker. See [#600](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/600).

## v1.0.1

* BUGFIX: keep the query editor settings saved in the browser separate from the built-in Prometheus datasource. Previously, both plugins shared the same storage keys and overwrote each other's default editor mode and last used labels.
* BUGFIX: respond with a client error instead of crashing the backend when the `vmui` link request has no body or invalid JSON.
* BUGFIX: stop including the full request URL, which may carry credentials and custom query parameters, in query error messages and logs.

* DEPENDENCY: update `golang.org/x/net` to v0.62.0 to fix [GO-2026-6860](https://pkg.go.dev/vuln/GO-2026-6860) and [GO-2026-6866](https://pkg.go.dev/vuln/GO-2026-6866).

## v1.0.0

* BUGFIX: send query parameters in the request body when the `HTTP method` setting is `POST`, so large queries no longer fail with `431 Request Header Fields Too Large` behind proxies that limit the URL length. The same applies to metadata requests such as label and series lookups. See [#550](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/550).
  - **Note:** VictoriaMetrics still limits the query length with its `-search.maxQueryLen` flag (16 KiB by default), so very long expressions need that flag raised on the VictoriaMetrics side. See [the list of command-line flags](https://docs.victoriametrics.com/victoriametrics/single-server-victoriametrics/#list-of-command-line-flags).

* BUGFIX: keep WITH templates intact when ad hoc filters or the `Filter for value` action in Explore add label filters to a query. Previously such queries were rewritten into invalid MetricsQL and failed with a `422` error. Filters are now also added to every `or` alternative inside `{...}` and to metrics defined inside WITH templates, and label values are escaped. See [#551](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/551).
* BUGFIX: keep the dashboard in its folder when saving WITH templates. Previously the save request did not pass the folder, so Grafana [moved the dashboard to the root level](https://archive.grafana.com/docs/grafana/v12.3/developers/http_api/dashboard/#create--update-dashboard), which made it unavailable to users without permissions on the root folder. See [#563](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/563). Thanks to @evkuzin for contributing.
* BUGFIX: show the `Dashboard has been modified` message when saving WITH templates on Grafana 13. Grafana 11 and 12 report a stale dashboard version with the [documented HTTP 412](https://archive.grafana.com/docs/grafana/v12.3/developers/http_api/dashboard/#create--update-dashboard), while Grafana 13 [responds with HTTP 409](https://github.com/grafana/grafana/blob/v13.2.2/pkg/api/dashboard.go#L544-L548), which previously left the dialog open without any message. See [#563](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/563). Thanks to @evkuzin for contributing.
* BUGFIX: fix WITH templates in Explore: a saved template used to be ignored, now it is applied to the query and kept after a page reload, in shared Explore links and after `Add to dashboard`.
* BUGFIX: show the metrics of a query that uses a WITH template in the `Export data` dialog. Previously such a query had no selectors to export.

## v0.26.1

* MAINTENANCE: fix the frontend build of the plugin.

## v0.26.0

* FEATURE: align `start` and `end` of range queries to the query step. See [#539](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/539).
  - **Note:** if a query returns 50 or more data points, VictoriaMetrics shifts `start` and `end` a bit further on its own side to make response caching work, so the returned timestamps may not match the selected time range exactly. Add `nocache=1` to the datasource custom query parameters to turn this off.

* BUGFIX: bring back warning about partial response. See [#542](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/542). Thanks to @ilyalabun for contributing.
* BUGFIX: send `start`, `end` and `time` query params as unix milliseconds instead of whole seconds, so zoomed-in graphs with sub-second steps are no longer cut off at the edges. See [#539](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/539).

## v0.25.2

* BUGFIX: fix client-side crash when opening the variable editor with the `Label values` query type on Grafana 13.x. See [#532](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/532).

* MAINTENANCE: remove the upper bound from the supported Grafana versions (`grafanaDependency` is now `>=11.6.11 <12 || >=12.0.10 <12.1 || >=12.1.7 <12.2 || >=12.2.5`), so the plugin is not marked as unsupported on new Grafana releases. Grafana versions where the plugin cannot load (`12.0.0-12.0.9`, `12.1.0-12.1.6`, `12.2.0-12.2.4`) remain unsupported.

## v0.25.1

* BUGFIX: keep the range vector (e.g. `[24h]`) when the query builder parses `holt_winters`, `predict_linear`, `idelta`, `deriv` and `resets`. Previously, the Range field disappeared after reopening the panel or switching from Code to Builder view, and editing other parameters produced an invalid query. See [#528](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/528).
* BUGFIX: fix autocomplete not triggering when the cursor is placed after a middle comma inside a label selector (e.g. `metric{job="j1",^host="h2"}`). See [#522](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/522).

## v0.25.0

* FEATURE: allow exporting label-only selectors such as `{job="prometheus"}` from the Export Data dialog. Previously the export button required a named metric in the query. See [#471](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/471). Thanks to @dmedovich for contributing.
* FEATURE: move the timestamp column first in exported CSV files and change the download to a direct link to avoid loading large datasets into the browser. Column order is controlled via the `format` parameter. See [#471](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/471). Thanks to @dmedovich for contributing.
* FEATURE: provide a plugin binary for OpenBSD. Thanks to @ledeuns for contributing.

* BUGFIX: preserve metric names containing special characters (e.g. `CellTemp(1)[°C]`) in the Export Data flow. Such names are now wrapped into a `__name__="..."` matcher, producing a parseable selector. See [#508](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/508).
* BUGFIX: fix selector validation errors in the Metrics Browser being reported as "undefined series found". Errors are now shown as a clear message. See [#471](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/471). Thanks to @dmedovich for contributing.
* BUGFIX: make label keys in the Export Data CSV options available even when the query has not been executed yet. Previously they were derived from the current panel response, so opening the export dialog before running the query (or on a query that returned no data) left the labels picker empty.

## v0.24.0

* FEATURE: store WITH templates as a hidden dashboard variable instead of datasource settings. Templates are now automatically exported/imported with dashboards and support Grafana variable reactivity. See [#490](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/490).
  **Migration guide:** existing templates from datasource settings continue to work automatically — no action is required. To fully migrate a dashboard to the new storage:
    1. Open any panel on the dashboard in edit mode.
    2. Click the `WITH templates` button (gear icon) and click `Save`.
    3. All panels on the dashboard will be automatically migrated in a single step.
    4. Save the dashboard to persist the changes.

* BUGFIX: fix instant queries returning no data when the auto-calculated step is smaller than the metric scrape interval. The minimum step for instant queries is now enforced at 5 minutes unless the user explicitly sets a lower value via the `Min step` field. See [#491](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/491).
* BUGFIX: fix autocomplete inserting duplicate prefix for metric names containing dots (e.g. `kubernetes.pod.id`). See [#493](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/493).

## v0.23.4

* MAINTENANCE: update Grafana dependency range to support version 13.x.x.

## v0.23.3

* BUGFIX: fix health check URL generation when using vmauth with URL rewriting by replacing `/-/healthy` endpoint with `/api/v1/query?query=1`. This ensures health checks go through the same URL path as real queries, validating actual VM backend reachability. See [#468](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/468) and [#482](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/482).

* MAINTENANCE: fix Grafana plugin source code validation failure caused by dependency version mismatch after yarn 4 migration.

## v0.23.2

* BUGFIX: enhance error handling in datasource responses to include detailed error messages. See [#474](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/474).
* BUGFIX: fix an issue with Metrics Browser hangs when the datasource has many metrics. See [#469](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/469).

## v0.23.1

* BUGFIX: fix plugin Grafana dependencies to ensure compatibility with Grafana version 12.4.x. See [#462](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/462).

## v0.23.0

* BREAKING: change the supported Grafana version to `>=11.6.11 <12` || `>=12.0.10 <12.1` || `>=12.1.7 <12.2` || `>=12.2.5` to ensure compatibility with [`@grafana/plugin-ui`](https://github.com/grafana/plugin-ui) and React 19. This drops support for other versions of Grafana.

* BUGFIX: fix an issue where requests failed with compression formats other than gzip, resulting in "No metrics found" errors. See [#455](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/455).

## v0.22.0

* FEATURE: merge metadata with all available metrics in the query builder. This ensures users can see all available metrics in the metrics explorer, with proper type information when available, while still being able to select metrics that don't yet have metadata defined. See [#442](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/442).
* FEATURE: add export button that allows export data in JSON line and CSV formats via [API](https://docs.victoriametrics.com/victoriametrics/single-server-victoriametrics/#how-to-export-time-series). See [#441](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/441).

* BUGFIX: add FreeBSD (amd64) build target for datasource backend. See [#446](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/446).

## v0.21.0

* FEATURE: add metrics metadata exploration to the query builder. The button with the book-open icon opens the metrics explorer modal, where the user can explore the metrics metadata. See [#417](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/417).

## v0.20.1

* DEPENDENCY: upgrade `grafana-plugin-sdk-go`.

## v0.20.0

* FEATURE: add a setting to the datasource configuration to choose the api for label names and label values. If enabled, the datasource will use the `/api/v1/labels` for the label names and the `/api/v1/label/<label>/values` endpoint for label values. See [#187](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/187).

* BUGFIX: fix [React Router vulnerability to XSS via Open Redirects](https://github.com/advisories/GHSA-2w69-qvjg-hvjx) by updating the transitive dependencies: grafana packages. See [pr #426](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/426).
* BUGFIX: fix time range rounding for the small intervals. See [#310](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/310).

## v0.19.7

* BUGFIX: fix an issue where `Min step` > `Min interval` causes an empty graph. See [#377](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/377).

## v0.19.6

* BUGFIX: fix an issue where the `Prettify query` action caused the refId to be deleted. See [#397](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/397).
* BUGFIX: fix 'auto' legend labels. Now only the label value is displayed if there is only one label. See [#407](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/407).

## v0.19.5

* BUGFIX: fix applying `WITH` template to the query expression. See [#397](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/397).
* BUGFIX: fix applying `Custom query parameters` when querying from Grafana variables. See [#396](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/396).

## v0.19.4

* BUGFIX: fix the problem with health check URL generation where the `/select/` prefix was incorrectly included in the health endpoint path. Health check is working properly now. See [#388](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/388).

## v0.19.3

* BUGFIX: auto-calculate `step` param for range queries consistently with other datasources. Before, `step` between datapoints on the graph could have use unexpected values depending on the time range. See [#383](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/383)
* BUGFIX: fix issue with intervals less than 1 second not being handled correctly in time parsing. See [#376](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/376)
* BUGFIX: fix issue with heatmap producing empty data or wrong visualization. See [#382](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/382).
* BUGFIX: fix issue when an instant query on a Stat panel returns `No Value`. See [#385](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/385).
* BUGFIX: fix graph visualization issue when query tracing is enabled. Before, enabled tracing could produce response errors.

## v0.19.2

* BUGFIX: fix the issue with dashboards showing no data when the `format` field was undefined. Now the `format` defaults to `time_series` when not explicitly set, ensuring proper data visualization for existing queries and dashboards. See [#377](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/377)

## v0.19.1

* BUGFIX: fix duplication of statistics panels. See [#372](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/372)

## v0.19.0

* FEATURE: upgrade Go builder from Go1.24.2 to Go1.25. See [Go1.25 release notes](https://tip.golang.org/doc/go1.25).

* BUGFIX: fix incorrect field unmarshalling when rendering query results as a table. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/354)
* BUGFIX: fix issue with concurrent map writes when performing multiple requests to the datasource. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/363)

## v0.18.3

* BUGFIX: fix the calculation of the `step` parameter and lookbehind window for the `range` queries if the `$__rate_interval` variable is used. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/347).
* BUGFIX: fix parsing of the datasource settings, enable usage of the scrape interval when the lookbehind window is calculated for the query url. See [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/349).
* BUGFIX: fix handling of the 'auto' legend mode so series labels are generated correctly. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/350).
* BUGFIX: fix an issue where line charts were incorrectly connecting data points across missing (null) values despite the "Connect null values" panel setting being set to "Never". See [#364](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/364).

## v0.18.2

* BUGFIX: fix regression of the plugin that cause the plugin to not work with `values`, `with template` and `names` queries. Fix comments after the plugin verification procedure.

## v0.18.1

* BUGFIX: upgrade `jest` library version to fix vulnerability warning.

## v0.18.0

* BREAKING: increase minimum required Grafana version to `>=10.4.0` to ensure compatibility with [`@grafana/plugin-ui`](https://github.com/grafana/plugin-ui). This drops support for older Grafana versions.

* FEATURE: preserve variable expression when switching between compatible variable types. See [#332](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/332).

## v0.17.0

* FEATURE: add support for the `default` binary operator in the visual query builder. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/296).

* BUGFIX: add a rollup field to rollup_rate function. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/316).

## v0.16.0

* FEATURE: add support dots in label name. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/205).
* FEATURE: update Visual Query Builder code from Grafana upstream.
  Thanks to @SammyVimes for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/318).

* BUGFIX: fix label filter value loading for metric names with special characters. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/131).
* BUGFIX: fix an issue in Grafana 10.1.5 where creating a variable using label_values is not possible. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/319).

## v0.15.1

* Added PDC support. See [this issue](https://github.com/VictoriaMetrics/VictoriaMetrics/issues/5624).

## v0.15.0

* Added PDC support. See [this issue](https://github.com/VictoriaMetrics/VictoriaMetrics/issues/5624).

## v0.15.0-alpha2

* BUGFIX: removed version constraint for secure proxy configuration

## v0.15.0-alpha1

**Update Note 1:** This is an alpha release. We do not recommend using it in production.

* Added PDC support. See [this issue](https://github.com/VictoriaMetrics/VictoriaMetrics/issues/5624).

## v0.14.0

* FEATURE: automatically escape metric and label names in the query builder. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/266).

* BUGFIX: fix an issue where the `vmui` link had an incorrect address of the type `about:blank`. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/288).
* BUGFIX: fix change of the selected time range when aligning query intervals. See [#275](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/275).

## v0.13.4

* BUGFIX: fix error when response detected as not a wide series. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/286).
* BUGFIX: fix the inspector query while press on refresh button.
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/239).

## v0.13.3

* BUGFIX: correctly calculate step for the instant query, use `5m` step for the alerting queries if interval wasn't explicitly set by user. This change reduces alerts flapping for Grafana managed alerts. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/276).

## v0.13.2

* BUGFIX: use `5m` step for the alerting queries if interval wasn't explicitly set by user. This change reduces alerts flapping for Grafana managed alerts. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/276). 

## v0.13.1

* BUGFIX: cleanup README.md for the plugin. Clarify how to make release. See [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/269).

## v0.13.0

* FEATURE: enable plugin sign procedure for new releases. See [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/264) and [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/265).

## v0.12.2

* FEATURE: change `localStorage` key names to avoid collisions with other systems. See [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/259).

* BUGFIX: clean up the plugin codebase after the plugin verification procedure. See [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/260) and [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/261).

## v0.12.1

* BUGFIX: fix issue with including the lezer-metricsql package to the build and fix public folder. See [this PR](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/256).
* BUGFIX: fix plugin loading for query formatting in the editor. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/234).
* BUGFIX: fix issue with "Prettify query" functionality corrupting dashboard JSON model. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/242).

## v0.12.0

⚠️ **Breaking Change: Plugin ID Updated**  
**Update Note 1:**  
In the new version of the plugin, the plugin ID has been updated. The new plugin ID is `victoriametrics-metrics-datasource`. **This is a breaking change**: Grafana will treat this as a new plugin.
- You must update the `allow_loading_unsigned_plugins` field in the `grafana.ini` or `defaults.ini` configuration file.  
  **Example:**
    ```ini  
    allow_loading_unsigned_plugins = victoriametrics-metrics-datasource  
    ```
- If you are using provisioning, update the `type` field to `victoriametrics-metrics-datasource` in your provisioning configuration.
- After making these changes, you must restart the Grafana server for the updates to take effect.

* FEATURE: update plugin id name to `victoriametrics-metrics-datasource` after the review while sign procedure. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/233).

## v0.11.1

* BUGFIX: fix checksum calculation for release files.

## v0.11.0

* FEATURE: include request url in the `got unexpected response status code` error message for troubleshooting.
  Thanks to @chenlujjj for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/243).

* BUGFIX: fix issue with variables not working in adhoc filters. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/235).
* BUGFIX: fix query type switching when creating alerts in Grafana. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/237)


## [v0.10.3](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.10.3)

* BUGFIX: fix query loading when using multiple visible queries in a panel. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/223).
* BUGFIX: fix escaping when selecting metrics in the metrics browser. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/214).
* BUGFIX: fix incorrect step calculation in annotation queries. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/217).

## [v0.10.2](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.10.2)

* BUGFIX: fix the inspector query while press on refresh button. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/215).
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/216).

* BUGFIX: fix shows the value after prettified request in the table view. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/218).
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/219).

## [v0.10.1](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.10.1)

* BUGFIX: fixed healthcheck

## [v0.10.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.10.0)

* FEATURE: set the default query type to `instant` when creating alerting rules. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/205).

* BUGFIX: removed `/select/`-prefixed part of path for /health endpoint requests. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/208).

## [v0.9.1](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.9.1)

* BUGFIX: fix parsing dots in the the `label_values` function in the query builder. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/198).
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/199).

## [v0.9.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.9.0)

* FEATURE: make retry attempt for datasource requests if returned error is a temporary network error. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/193)

## [v0.8.5](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.8.5)

* BUGFIX: restore support for Grafana versions below `10.0.0`. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/159).
* BUGFIX: fix issue with forwarding headers from datasource to the backend or proxy.
  It might be helpful if a user wants to use some kind of authentication. See [this issue](https://github.com/VictoriaMetrics/victorialogs-datasource/issues/54).

## [v0.8.4](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.8.4)

* BUGFIX: fix label join function in builder mode. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/162).
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/174).
* BUGFIX: add missing rollup functions to the builder suggestion list. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/152).
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/180).
* BUGFIX: properly apply ad-hoc filters for some rollup functions. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/175).
  Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/180).

## [v0.8.3](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.8.3)

* BUGFIX: fix an issue with prettify query if the query includes Grafana variables in the lookbehind window. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/166).
* BUGFIX: fix an issue with ad-hoc filters applied to variables in query. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/167). Thanks to @yincongcyincong for [the pull request](https://github.com/VictoriaMetrics/victoriametrics-datasource/pull/170).

## [v0.8.2](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.8.2)

* BUGFIX: fix parsing of label names with special characters for the query builder. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/131#issuecomment-2105662179).

## [v0.8.1](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.8.1)

* BUGFIX: fix an issue in the template variable service where accessing the `datasource` property of `undefined` caused a failure. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/150).

## [v0.8.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.8.0)

* FEATURE: add variable type selector to optimize API usage, favoring [/api/v1/labels](https://docs.victoriametrics.com/victoriametrics/url-examples/#apiv1labels) and [/api/v1/label/.../values](https://docs.victoriametrics.com/victoriametrics/url-examples/#apiv1labelvalues) over [/api/v1/series](https://docs.victoriametrics.com/victoriametrics/url-examples/#apiv1series). See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/144)

* BUGFIX: correct parsing the Annotations queries when template variables are used. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/146)

## [v0.7.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.7.0)

* FEATURE: add visually highlight partial responses. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/142)

* BUGFIX: correct the queries for `Label Filters` and `Metrics Browser` for metrics with special characters. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/140)

## [v0.6.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.6.0)

* FEATURE: add support metrics with special characters in query builder. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/131)

* BUGFIX: fix the default link to vmui. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/132)
* BUGFIX: fix the parsing logic in `renderLegendFormat` to correctly replace legend label names. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/133)
* BUGFIX: fix query editor which produce a lot of requests for alerting rule evaluation. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/134)

## [v0.5.1](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.5.1)

* BUGFIX: fix query builder logic to correctly parse metric names with dots. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/128)

## [v0.5.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.5.0)

* FEATURE: add Windows support for backend plugin. See how to build backend plugin for various platforms [here](https://github.com/VictoriaMetrics/victoriametrics-datasource#3-how-to-build-backend-plugin). See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/67).
* FEATURE: migrate to React to prevent warnings about the discontinuation of Angular support. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/102).
* FEATURE: add `--version` flag for backend datasource binary. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/68).
* FEATURE: add a warning window about using `WITH templates` for not yet created dashboards. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/123).
* FEATURE: add a separate scope for storing `WITH templates` for the Explore tab.

* BUGFIX: fix incorrect parsing when switching between code/builder modes in query editor. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/112)

## [v0.4.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.4.0)

* FEATURE: add datasource settings for limiting the number of metrics during discovery. The proper limits should protect users from slowing down the browser when datasource returns big amounts of discovered metrics in response.  See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/82).
* FEATURE: add a `prettify query` icon, which when clicked, formats the query. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/86).
* FEATURE: change the style of the buttons `WITH templates` and `Run in vmui` to icons.

* BUGFIX: correctly handle custom query parameters in annotation queries. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/95)
* BUGFIX: fix the duplication of labels in the legend when using expressions. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/93)
* BUGFIX: fix the loading of metrics in the `metrics browser`. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/98)
* BUGFIX: fix an issue where `metricsql` functions were not properly processed. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/66)

## [v0.3.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.3.0)

* FEATURE: Improvements to WITH Templates (see [this comment](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/35#issuecomment-1578649762)):
  - The management of `WITH templates` has been transferred from datasource settings to the panel editing page;
  - Improved display of templates in auto-complete hints;
  - Enabled auto-complete within curly braces for filters defined in templates;
  - Added support for Grafana variables such as `$__interval`, `$__rate_interval`, etc. in WITH expression validation;
  - Fixed the link to `vmui` when using `WITH templates`.

## [v0.2.1](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.2.1)

* BUGFIX: respect the time filter change on updating dashboard variables. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/47)

## [v0.2.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.2.0)

* FEATURE: add the ability to define expressions for each panel so that users can define WITH templates once and then reuse them. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/35).
* FEATURE: add support MetricsQL to query builder. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/66).
* FEATURE: add the ability to change the link for [Run in VMUI](https://docs.victoriametrics.com/victoriametrics/#vmui) button. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/61).

* BUGFIX: fix the tracing display for Grafana version 9.4.
* BUGFIX: support label with dots in names for template function `label_values()`. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/74).

## [v0.1.3](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.1.3)

Released at 08-03-2022

* FEATURE: Add links to VMUI from the query panel. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/34).
* FEATURE: Add option to show query trace from the query panel. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/36) and [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/53).
* FEATURE: Change license to AGPLv3. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/22).

* BUGFIX: respect time filter for variables update. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/47)

## [v0.1.2](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.1.2)

Released at 21-12-2022

* FEATURE: add annotation support
* FEATURE: add datasource backend

## [v0.1.1](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.1.1)

Released at 17-11-2022

* BUGFIX: Add enum `AbstractLabelOperator`. See [this issue](https://github.com/VictoriaMetrics/victoriametrics-datasource/issues/14)

## [v0.1.0](https://github.com/VictoriaMetrics/victoriametrics-datasource/releases/tag/v0.1.0)

Released at 11-11-2022
