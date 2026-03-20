# Simple Go TCP Server
A minimalist Go implementation of a TCP server that simulates a long-running process and returns a raw HTTP response.

## Overview
The application listens for TCP connections on port 1729. It utilizes Go routines to handle multiple concurrent clients without blocking the main acceptance loop. Each connection undergoes a simulated 10 second processing delay before receiving a standard HTTP response.

## Usage
Save the source code as main.go.

## Run the server:

```bash
go run main.go
```
Test the connection from a separate terminal:

```bash
curl http://localhost:1729
```
## Technical Components
**TCP Listening:** net.Listen("tcp", ":1729") initializes the server. It binds the application to the specified port and prepares the operating system to queue incoming connection requests.

**The Accept Loop:** listener.Accept() is a blocking system call. The program execution halts at this line until a client initiates a TCP handshake. Once a connection is established, the function returns a net.Conn object.

## Concurrency with Goroutines
The statement go do(conn) is critical for performance.

**Without go statement:** The server would handle one client at a time. If Client A connects, the server waits 10 seconds to finish the do function before it can call Accept() again for Client B.

**With go statement:** The server offloads the do function to a lightweight thread (goroutine). The main loop immediately returns to Accept(), allowing Client B to connect even while Client A is still in the 10 second sleep period.

## Data Handling
**conn.Read(buf):** Reads data from the socket into a byte slice. This is a blocking call that waits for the client to send data.

**time.Sleep(10*time.Second):** Simulates heavy computational work or database latency.

**conn.Write(...):** Sends a raw byte stream back to the client. The string provided follows the HTTP/1.1 protocol format so that web browsers and tools like curl can interpret the result correctly.

## Execution Flow
**Start:** Server runs and blocks at listener.Accept().

**Connection:** A user runs curl. Accept() returns the connection.

**Branching:** A goroutine starts the do function. The main loop immediately blocks at Accept() again, ready for a second user.

**Processing:** Inside the goroutine, conn.Read captures the incoming HTTP header. The system logs "Processing Request" and pauses for 10 seconds.

**Response:** After the pause, the server writes "Hello World!" to the socket and closes the connection.

**Cleanup:** conn.Close() releases the file descriptor and resources associated with that specific connection.