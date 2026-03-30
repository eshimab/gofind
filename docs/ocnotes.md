## 2026-02-01: Go Web Scraper Implementation

### **24] Implementation complete**

I have implemented the web scraper using **Colly** on the `webfetch` branch.

#### Summary of Changes:
1. **Dependency:** Added `github.com/gocolly/colly/v2`.
2. **Fetcher Package:** Created `internal/fetcher/fetcher.go` with a `Fetch` `func` (`technical term`) that extracts the page title and links.
3. **Main Entry Point:** Updated `main.go` to accept a URL as a command-line `argument` (`technical term`).
4. **Automated Testing:** Updated `main_test.go` to use `httptest.Server` for local verification.

#### Usage:
```bash
go run . https://example.com
```

All tests passed successfully.

### **12] Detailed Overview of Colly**

`colly` is a high-level `framework` (`technical term`) designed specifically for web scraping and crawling in Go. It is built on top of the `net/http` (`package`) and provides a clean, asynchronous `API` (`technical term`) for handling complex scraping tasks.

#### Key Technical Features

*   **The Collector (`struct`):** The central `instance` (`technical term`) of Colly. You configure its behavior (like depth, allowed domains, and user agents) and register `callbacks` (`technical term`) to it.
*   **Callbacks (`pattern`):** Colly uses an event-driven `architecture` (`technical term`). You define what happens at different stages of the lifecycle:
    *   `OnRequest`: Triggered before a network request is made.
    *   `OnResponse`: Triggered after receiving a response.
    *   `OnHTML`: Triggered when a specific CSS `selector` (`string`) matches an element.
    *   `OnError`: Triggered if the request fails or a timeout occurs.
*   **Concurrency (`technical term`):** It can handle multiple simultaneous requests by managing a pool of `goroutines` (`technical term`) internally. You can limit the `parallelism` (`process`) to avoid overwhelming the target server.
*   **Automatic Cookie/Session Handling:** It maintains sessions automatically, which is useful for sites requiring logins.
*   **Rate Limiting:** Built-in support for `throttling` (`process`) requests based on domain patterns.

#### Syntactic Sugar in Colly
Colly uses **method chaining** (`syntactic sugar`) during configuration, allowing you to set up the `Collector` in a single fluent statement:

```go
c := colly.NewCollector(
    colly.AllowedDomains("example.com"),
    colly.MaxDepth(2),
)
```

### **93] Greedy vs. Lazy matching in attribute extraction**

In this specific case, you should **not** include the `?`.

#### Technical Reasoning

The `?` turns a `quantifier` into **Lazy Matching** (`non-greedy`), instructing the engine to stop at the earliest possible point. However, because you are using a **Negated Character Class** (`[^"]`), the regex is already physically unable to match past a double quote.

*   **`[^"]*`:** Matches any character that is **not** a quote. It will naturally stop when it hits the closing `"` because a quote is not part of its allowed set.
*   **`[^"]*?`:** Does the exact same thing but with more internal overhead, as the engine checks for the stopping condition after every single character.

#### Comparison Table

| Pattern       | Behavior                | Result on `key="value" next="..."`           |
| :------------ | :---------------------- | :------------------------------------------- |
| `="([^"]*)"`  | `Greedy` (within class) | Captures `value` (Correct)                   |
| `="([^"]*?)"` | `Lazy`                  | Captures `value` (Correct, but redundant)    |
| `="(.*)"`     | `Greedy` (wildcard)     | Captures `value" next="...` (Wrong)          |
| `="(.*?)"`    | `Lazy` (wildcard)       | Captures `value` (Correct - essential here) |

#### Summary

The `?` is essential when using the wildcard dot (`.`), but it is redundant when using a `negated character class` (`[^"]`). Stick with `[^"]*` for better performance and readability in your `regexp` (`regular expression`).
