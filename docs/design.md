
# Parsing pages



## Parsing html

1.  Curl full html
1.

### Initialize Html struct DocDataHtml

1.  MakeTargets - create map of tags and tag attribute keywords to keep

### Make regex string creators

1.  OpenTag - of the form `<(TAG\b[^>]*?)>`
2.  OpenAttTag of the form `<TAG\b[^>]*?\sATT="([^"]*?)"[^>]*?>`
4.  CaptureTagContent - of the form `\s*(.*?)\s*`
3.  Capture all Att-Value pairs `([a-zA-Z0-9_-]+)="([^>]*)"`
3.  CloseTag - of the form `</(TAG)>`

