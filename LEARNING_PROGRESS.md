# 📒 My System Design Learning Tracker

> A knowledge file for our teacher-style sessions. Updated after every topic so any new session can pick up exactly where we left off.

---

## 🧭 How We Learn (Session Rules)

1. I pick any chapter. We don't go in order.
2. The teacher reads the chapter and breaks it into **topics → subtopics**.
3. **Prerequisite check first:** the teacher lists the concepts the chapter assumes, asks which ones I know, and explains the unknown ones with simple examples before starting.
4. One small subtopic at a time, in **simple language**, with no big text dumps.
5. A quick check question after each piece.
6. **We move to the next topic only when I say "yes".**
7. This file is updated after each topic.

**Status legend:** ⬜ Not started · 🟡 In progress · ✅ Done · ⏭️ Skipped (already known)

---

## 📊 Overall Progress

| # | Chapter | Status | Current Position | Started | Completed |
|---|---|---|---|---|---|
| 01 | Scaling | ⬜ | – | – | – |
| 02 | Back Of the Envelope Estimation | ⬜ | – | – | – |
| 03 | System Design Framework | ⬜ | – | – | – |
| 04 | Rate Limiter | ⬜ | – | – | – |
| 05 | Consistent Hashing | ⬜ | – | – | – |
| 06 | Key-Value Store | ⬜ | – | – | – |
| 07 | Unique-Id Generator | ⬜ | – | – | – |
| 08 | URL Shortener | ⬜ | – | – | – |
| 09 | Web Crawler | ⬜ | – | – | – |
| 10 | **Notification System** | 🟡 | Topic 0: Prereq 2/11 (Push notifications & device tokens) | 2026-09-15 | – |
| 11 | News Feed System | ⬜ | – | – | – |
| 12 | Chat System | ⬜ | – | – | – |
| 13 | Search Autocomplete | ⬜ | – | – | – |
| 14 | Youtube | ⬜ | – | – | – |
| 15 | Google Drive | ⬜ | – | – | – |
| 16 | Proximity Service | ⬜ | – | – | – |
| 17 | Nearby Friends | ⬜ | – | – | – |
| 18 | Google Maps | ⬜ | – | – | – |
| 19 | Distributed Message Queue | ⬜ | – | – | – |
| 20 | Metrics Monitoring and Alerting System | ⬜ | – | – | – |
| 21 | Ad Click Event Aggregation | ⬜ | – | – | – |
| 22 | Hotel Reservation System | ⬜ | – | – | – |
| 23 | Distributed Email Service | ⬜ | – | – | – |
| 24 | S3-like Object Storage | ⬜ | – | – | – |
| 25 | Real-time Gaming Leaderboard | ⬜ | – | – | – |
| 26 | Payment System | ⬜ | – | – | – |
| 27 | Digital Wallet | ⬜ | – | – | – |
| 28 | Stock Exchange | ⬜ | – | – | – |

**Chapters completed:** 0 / 28

---

## 🧠 Concepts I Know (Global Prerequisite Bank)

Concepts already confirmed or learned. The teacher checks this list first so we never re-explain something I already know, even if it comes up in a different chapter.

| Concept | Status | Learned In / Source | Notes |
|---|---|---|---|
| Client–server & API | ✅ Learned | Ch 10 prereqs (2026-09-15) | Restaurant analogy; request → response; a server can also act as a client when it calls another API |

---

## 📘 Chapter Details

### Ch 10: Notification System 🟡

**Folder:** `10. Notification System/`
**Started:** 2026-09-15
**Current position:** Topic 0, explaining prerequisite 2 of 11 (Push notifications & device tokens). I asked for all 11 to be explained from scratch.

#### Prerequisites for this chapter
| # | Concept | Status |
|---|---|---|
| 1 | Client–server & API | ✅ |
| 2 | Push notifications & device tokens | 🟡 |
| 3 | Load balancer | ⬜ |
| 4 | Cache | ⬜ |
| 5 | Single Point of Failure (SPOF) | ⬜ |
| 6 | Horizontal vs. vertical scaling | ⬜ |
| 7 | Message queue | ⬜ |
| 8 | Workers | ⬜ |
| 9 | Microservices & cron jobs | ⬜ |
| 10 | Rate limiting | ⬜ |
| 11 | Retries & duplicate messages | ⬜ |

#### Topic Roadmap
| # | Topic | Subtopics | Status |
|---|---|---|---|
| 0 | Prerequisites | Concept check + explanations of unknown ones | 🟡 |
| 1 | Problem & requirements | Notification types (push/SMS/email) · soft real-time · platforms · triggers · scale (10M push, 1M SMS, 5M email per day) · opt-out | ⬜ |
| 2 | Collecting contact info | Device tokens on app install · email/phone on signup · device-token table vs. user table | ⬜ |
| 3 | First (basic) design | Trigger services · notification server (APIs, validation, fetching data) · third-party providers (APNs, FCM, Twilio, SendGrid) | ⬜ |
| 4 | Problems with the basic design | SPOF · hard to scale parts independently · performance bottleneck | ⬜ |
| 5 | Improved design | DB & cache moved out · multiple notification servers · one message queue per channel · workers | ⬜ |
| 6 | Reliability | Preventing data loss (notification log DB) · retries · deduplication with event IDs | ⬜ |
| 7 | Extra components | Templates · notification settings (opt-in/out) · rate limiting · retry mechanism · queue monitoring · event tracking/analytics · security (AppKey/AppSecret) | ⬜ |
| 8 | Full flow + recap | End-to-end walkthrough of the final design · key takeaways · quiz | ⬜ |

#### Session Log
| Date | What we covered | Where we stopped |
|---|---|---|
| 2026-09-15 | Chapter roadmap shown, prerequisite list shared. I asked for every prerequisite to be explained. | Prereq 1 ✅ → now Prereq 2: Push notifications & device tokens |

#### My Notes / Doubts
- _(add questions or "aha" moments here)_

---

<!--
TEMPLATE FOR A NEW CHAPTER (the teacher copies this when a chapter starts)

### Ch XX: <Name> 🟡

**Folder:** `XX. <Name>/`
**Started:** YYYY-MM-DD
**Current position:** Topic 0, prerequisite check

#### Prerequisites for this chapter
| # | Concept | Status |
|---|---|---|

#### Topic Roadmap
| # | Topic | Subtopics | Status |
|---|---|---|---|

#### Session Log
| Date | What we covered | Where we stopped |
|---|---|---|

#### My Notes / Doubts
-
-->
