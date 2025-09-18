import { Centrifuge } from "centrifuge";

let centrifuge: Centrifuge | null = null;

export async function connect(user: string) {
  const res = await fetch(`http://localhost:8080/token?user=${user}`);
  const { token } = await res.json();

  centrifuge = new Centrifuge("ws://localhost:8000/connection/websocket", {
    token,
  });

  centrifuge.connect();
  return centrifuge;
}

export function subscribe(channel: string, onMessage: (msg: any) => void) {
  if (!centrifuge) return;
  centrifuge
    .newSubscription(channel)
    .on("publication", (ctx) => {
      onMessage(ctx.data);
    })
    .subscribe();
}
