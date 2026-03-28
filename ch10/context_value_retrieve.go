package main

if traceID, ok := ctx.Value(traceIDKey{}).(string); ok {
    log.Printf("trace: %s", traceID)
}

