# SDKs

You can use TknGate with any SDK that lets you change the base URL. These small helpers do it for you.

They work with the OpenAI and Anthropic libraries you already use: they point them at TknGate and send your virtual key.

## Choose a provider

The provider is the first part of the URL, for example `http://localhost:7477/deepseek/v1`. You can use `openai`, `anthropic`, `deepseek`, `mistral`, `kimi`, `groq`, `ollama` or `gemini`.

## Languages

### Node.js / TypeScript
**Installation:**
```bash
npm install tkngate
```
**Usage:**
```javascript
const { wrapConfig, wrapAnthropicConfig } = require('tkngate');

// OpenAI client, sending to DeepSeek
const openai = new OpenAI(wrapConfig(
  {}, null, "http://localhost:7477/deepseek/v1"
));

// Anthropic
const anthropic = new Anthropic(wrapAnthropicConfig());
```

### Python
**Installation:**
```bash
pip install tkngate
```
**Usage:**
```python
from tkngate import wrap, wrap_anthropic

# OpenAI
client = wrap(OpenAI())

# Anthropic
client = wrap_anthropic(Anthropic())
```

### Go
**Installation:**
```bash
go get github.com/tkngate/tkngate/sdks/go/tkngate
```
**Usage:**
```go
import "github.com/tkngate/tkngate/sdks/go/tkngate"

// Wrap the standard HTTP client
client := tkngate.WrapClient(nil, "tkngate-sk-...", "openai", "session-123")
```

### Java
**Installation (Maven):**
```xml
<dependency>
    <groupId>com.tkngate</groupId>
    <artifactId>tkngate-sdk</artifactId>
    <version>1.0.0</version>
</dependency>
```
**Usage:**
```java
import com.tkngate.TkngateInterceptor;

OkHttpClient client = new OkHttpClient.Builder()
    .addInterceptor(new TkngateInterceptor("tkngate-sk-...", "openai", "session-123"))
    .build();
```

### Ruby
**Installation:**
```bash
gem install tkngate
```
**Usage:**
```ruby
require 'tkngate/faraday_middleware'

conn = Faraday.new do |f|
  f.request :tkngate
end
```

### C# / .NET
**Installation:**
```bash
dotnet add package Tkngate
```
**Usage:**
```csharp
using Tkngate;

var client = new HttpClient(new TkngateHandler());
```

### Rust
**Installation:**
```bash
cargo add tkngate
```
**Usage:**
```rust
use reqwest_middleware::ClientBuilder;
use tkngate::TkngateMiddleware;

let reqwest_client = reqwest::Client::new();
let client = ClientBuilder::new(reqwest_client)
    .with(TkngateMiddleware::new(None, None, None))
    .build();
```

### PHP
**Installation:**
```bash
composer require tkngate/tkngate
```
**Usage:**
```php
use Tkngate\TkngateMiddleware;
use GuzzleHttp\HandlerStack;
use GuzzleHttp\Client;

$stack = HandlerStack::create();
$stack->push(new TkngateMiddleware());
$client = new Client(['handler' => $stack]);
```
