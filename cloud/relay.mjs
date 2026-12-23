import { DurableObject } from "cloudflare:workers";

// The relay only handles encrypted session descriptions and challenge messages.
// The host owns one socket. A receiver needs a second socket only for pairing.
export class Room extends DurableObject {
  constructor(ctx, env) {
    super(ctx, env);
    ctx.setWebSocketAutoResponse(
      new WebSocketRequestResponsePair("ping", "pong"),
    );
  }
  async fetch(request) {
    const role = new URL(request.url).pathname.split("/").pop();
    const current = this.ctx.getWebSockets(role);
    if (role === "pad" && !this.ctx.getWebSockets("host").length)
      return new Response("Offline", { status: 503 });
    if (current.length) {
      if (role === "pad") return new Response("Busy", { status: 409 });
      for (const socket of current) socket.close(1000, "Replaced");
    }
    const [client, server] = Object.values(new WebSocketPair());
    this.ctx.acceptWebSocket(server, [role]);
    return new Response(null, { status: 101, webSocket: client });
  }
  webSocketMessage(socket, data) {
    const role = this.ctx.getTags(socket)[0];
    if (
      typeof data !== "string" ||
      data.length > 48000 ||
      (data !== "?" && !/^[A-Za-z0-9_-]+$/.test(data))
    ) {
      socket.close(1008, "Invalid");
      return;
    }
    if (role === "pad") {
      const n = (socket.deserializeAttachment() || 0) + 1;
      if (n > 2 || (n === 1) !== (data === "?")) {
        socket.close(1008, "Unexpected message");
        return;
      }
      socket.serializeAttachment(n);
    }
    for (const dest of this.ctx.getWebSockets(
      role === "host" ? "pad" : "host",
    )) {
      if (dest.readyState === 1) dest.send(data);
    }
  }
  webSocketClose(socket, code) {
    socket.close(code === 1000 ? 1000 : 1001);
  }
}
export default {
  fetch(r, env) {
    const url = new URL(r.url);
    if (["/", "/client.js", "/style.css", "/sw.js"].includes(url.pathname)) {
      url.search = "?ui=keyboard-1";
      return env.ASSETS.fetch(new Request(url, r));
    }
    const match = /^\/ws\/([a-f0-9]{64})\/(host|pad)$/.exec(url.pathname);
    if (
      !match ||
      r.method !== "GET" ||
      r.headers.get("Upgrade")?.toLowerCase() !== "websocket" ||
      r.headers.get("Origin") !== url.origin
    )
      return new Response("Not found", { status: 404 });
    return env.ROOM.get(env.ROOM.idFromName(match[1])).fetch(r);
  },
};
