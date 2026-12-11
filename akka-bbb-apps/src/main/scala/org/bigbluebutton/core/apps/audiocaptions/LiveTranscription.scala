package org.bigbluebutton.core.apps.audiocaptions

// Whether a meeting has live transcription: it does unless its disabledFeatures
// contain liveTranscription. Both the transcript handler and the speech-locale
// handler ask here, so a client that does not hide the controls gets the same
// answer as html5.
object LiveTranscription {
  val Feature = "liveTranscription"

  def isEnabled(disabledFeatures: Seq[String]): Boolean = !disabledFeatures.contains(Feature)
}
