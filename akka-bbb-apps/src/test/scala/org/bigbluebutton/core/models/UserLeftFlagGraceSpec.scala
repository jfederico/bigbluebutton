package org.bigbluebutton.core.models

import org.scalatest.flatspec.AnyFlatSpec
import org.scalatest.matchers.should.Matchers

class UserLeftFlagGraceSpec extends AnyFlatSpec with Matchers {

  private val now = 1000000L

  "isUserLeftFlagExpired" should "keep a user who left less than the grace period ago" in {
    Users2x.isUserLeftFlagExpired(UserLeftFlag(left = true, leftOn = now - 15000), now, graceMs = 30000) should be(false)
  }

  it should "expire a user who left more than the grace period ago" in {
    Users2x.isUserLeftFlagExpired(UserLeftFlag(left = true, leftOn = now - 15000), now, graceMs = 10000) should be(true)
  }

  it should "not expire a user who has not left" in {
    Users2x.isUserLeftFlagExpired(UserLeftFlag(left = false, leftOn = 0), now, graceMs = 0) should be(false)
  }

  it should "not expire a flag without a time" in {
    Users2x.isUserLeftFlagExpired(UserLeftFlag(left = true, leftOn = 0), now, graceMs = 0) should be(false)
  }
}
