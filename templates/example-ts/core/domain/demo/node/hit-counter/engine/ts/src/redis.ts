// Minimal Redis protocol client, without dependencies, for the example only.
import { connect } from "node:net";

export type Reply = string | number | null;

// Without REDIS_URL, uses the default port on this machine.
function options() {
  const url = process.env.REDIS_URL ? new URL(process.env.REDIS_URL) : null;
  return { host: url?.hostname, port: Number(url?.port || 6379) };
}

function parse(data: string): Reply | undefined {
  const end = data.indexOf("\r\n");
  if (end < 0) return undefined;
  const head = data.slice(1, end);
  if (data[0] === "-") throw new Error(head);
  if (data[0] === ":") return Number(head);
  if (data[0] === "+") return head;
  if (head === "-1") return null;
  const body = data.slice(end + 2);
  return body.endsWith("\r\n") ? body.slice(0, -2) : undefined;
}

export function command(...args: string[]): Promise<Reply> {
  const request = `*${args.length}\r\n` + args.map((a) => `$${Buffer.byteLength(a)}\r\n${a}\r\n`).join("");
  return new Promise((resolve, reject) => {
    const socket = connect(options());
    let received = "";
    socket.setEncoding("utf8");
    socket.setTimeout(1000, () => socket.destroy(new Error("tempo esgotado")));
    socket.on("connect", () => socket.write(request));
    socket.on("error", reject);
    socket.on("close", () => reject(new Error("connection closed")));
    socket.on("data", (chunk) => {
      received += chunk;
      try {
        const reply = parse(received);
        if (reply === undefined) return;
        resolve(reply);
      } catch (error) {
        reject(error);
      }
      socket.end();
    });
  });
}
