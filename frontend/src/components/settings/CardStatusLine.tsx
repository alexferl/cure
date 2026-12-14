import { Show } from "solid-js"
import { StatusAlert } from "../StatusAlert"
import type { CardStatus } from "./cardStatus"

type Props = {
  status: CardStatus
}

// CardStatusLine renders a card's result directly under its controls. Results
// are local: a message shows up on the card whose button produced it, so it is
// visible without scrolling even on a long Settings page. StatusAlert clears
// results after a few seconds; errors stay until the player dismisses them or
// acts again.
export function CardStatusLine(props: Props) {
  return (
    <Show when={props.status.message()}>
      <StatusAlert
        message={props.status.message()}
        error={props.status.error()}
        tone={props.status.tone()}
        class="mt-1"
        onDismiss={props.status.clear}
      />
    </Show>
  )
}
