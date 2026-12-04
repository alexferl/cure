import "@testing-library/jest-dom/vitest"
import { cleanup } from "@solidjs/testing-library"
import { afterEach } from "vitest"

// jsdom does not implement the Web Animations API. Solid UI's presence
// primitives wait on it when dialogs/selects close.
if (!Element.prototype.getAnimations) {
  Element.prototype.getAnimations = () => []
}

// Cleanup after each test case
afterEach(() => {
  cleanup()
})
