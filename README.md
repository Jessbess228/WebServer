# Steps I took to build this 
First I created a webserver to handle json events sent to a local host via postman 

Then I went to the Otel docs to learn about setting up instrumentation (https://opentelemetry.io/docs/languages/go/instrumentation/)
Then I added:
- Traces: spans are created each time the request is 'handled'. see Explanation 1a & 1b.
- Logs: 




# Explanation 1a: Role of  HTTP Middleware

Nested handlers are http middleware because each handler takes in a handler and returns another handler.
Nesting happens because each handler needs the context that the previous handler outputed. 

eg. Tracing(Auth(Logging(mux)))

1. Tracing  →  calls next.authHandler
2. Auth     →  calls next.loggingHandler
3. Logging  →  calls next.mux

Q: why don't we store the context in a global variable and update it. 
A: Because many requests happen at the same time and each handler would want to update global context to have its own values. This is why we have to keep local context within the chain of handlers that need it.


# Explanation 1b: Role of Traces
A request goes through many things in its journey, and by collecting meta data for each situation it is in, we can see any hiccups or slowness along the way. To trace I made a span each time the request is handled to collect viewable meta data.


