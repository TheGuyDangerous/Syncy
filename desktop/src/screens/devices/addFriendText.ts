import { errorMessage, type AddFriendResult } from "../../lib/api";
import { deviceName } from "../../lib/format";

export function resultText({ device, delivered }: AddFriendResult, wereFriends: boolean): string {
  const who = deviceName(device);
  if (device.trusted) {
    return wereFriends
      ? `You're already friends with ${who}.`
      : `${who} had already sent you a request, so you're now friends.`;
  }
  return delivered
    ? "Request sent. They need to accept it on their device."
    : "Request saved. Their device isn't reachable right now, so Syncy will keep trying.";
}

export function friendlyError(e: unknown): string {
  const message = errorMessage(e);
  if (message.includes("not a Syncy invite code")) {
    return "That isn't a Syncy invite code. Check that you copied all of it.";
  }
  if (message.includes("own invite code")) {
    return "This is your own invite code. Paste the one from their Devices screen.";
  }
  return `Couldn't send the request: ${message}`;
}
