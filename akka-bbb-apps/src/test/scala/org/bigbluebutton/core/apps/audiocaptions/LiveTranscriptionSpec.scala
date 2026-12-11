package org.bigbluebutton.core.apps.audiocaptions

import org.scalatest.flatspec.AnyFlatSpec

// The liveTranscription switch the transcript and speech-locale handlers share.
class LiveTranscriptionSpec extends AnyFlatSpec {

  it should "be enabled when disabledFeatures does not contain liveTranscription" in {
    assert(LiveTranscription.isEnabled(Vector.empty))
    assert(LiveTranscription.isEnabled(Vector("polls", "captions")))
  }

  it should "be disabled when disabledFeatures contains liveTranscription" in {
    assert(!LiveTranscription.isEnabled(Vector("liveTranscription")))
    assert(!LiveTranscription.isEnabled(Vector("chat", "liveTranscription")))
  }
}
