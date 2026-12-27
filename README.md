# TriviaQuiz

A trivia quiz for [signalbot](https://github.com/robdevops/signalbot).
`/quiz` has the bot's own model write a few questions on a topic. Some are
multiple choice (A–D), some are answered in a word or two. Players reply to
the quiz's messages, the bot reveals each answer, and at the end it ranks
the players and keeps a 7-day scoreboard.

```
/quiz                      a quiz of general knowledge (QUIZ_QUESTIONS questions of QUIZ_TIME, default 5 of 35s)
/quiz 80s music            a quiz on a topic, up to 60 characters
/quiz 80s music 5 45s      with a number of questions (1 to 10) and a time for each (10s to 2m), at the end, in either order
/quiz start                in the lobby, start now with 2 or more joined; it counts as your join (only the player who started it)
/quiz wait                 in a lobby without buttons, start 30s later each time, up to the 15-minute limit (only the player who started it)
/quiz end, /quiz stop      finish now: the open question's answer and the results, or call the lobby off (only the player who started it)
/quiz scores               this chat's totals over the last 7 days
```

## How to play

- **Joining.** In a group, press ✅ under the quiz's intro (on
  Telegram and other chats with buttons; press it again to leave), or react to the intro with any
  emoji (Signal; reactions count everywhere). Whoever starts it must join
  too. It needs at least 2 players. On Signal it starts 30 seconds after
  the last one joins; with buttons, when its starter presses ▶️ (✖️ calls it off).
  Either way it is called off if it hasn't started after 15 minutes. The
  questions are written while you join; if you're all in first, the bot
  says "🧠 Writing the questions…" and starts once they're ready. On
  Telegram the bot sees reactions only as a group admin.
- **The lobby's buttons.** Where the chat has buttons (not Signal), the
  intro has one row: `✅ 2` (Ready, for anyone, pressed again to leave; it shows how many joined),
  then, for the player who started the quiz only, `Rounds: 5`, ▶️ (Start;
  it shows once 2 have joined, and pressing it counts as joining) and ✖️
  (Cancel). `Rounds` switches between what the quiz was started with and double
  that, up to 10, and the intro is updated to the new number; each question's time is the command's (or the
  default). On Signal, type `/quiz start`, `/quiz stop` and `/quiz wait`
  instead.
- **DMs.** There is no lobby: the quiz starts at once. Any message you
  send is an answer.
- **Answering.** In a group, reply to one of the quiz's messages. For
  multiple choice, reply with the letter. For free text, reply with the
  answer: case and small typos don't matter, numbers must be exact. Words
  the question already gives can be left out ("Monster" for Monster
  Beverage when it asks which beverage company), though what's left must
  then be spelt right, and a compound can be one word or two ("clown
  fish").
- **Changing your mind.** Your last answer before time is up counts. The
  bot reacts ✏️ to each answer it counts (✍ on Telegram, which has no ✏️
  reaction).
- **Hurry up.** The bot reacts ⏰ to a question with 5 seconds left (😱
  on Telegram, which doesn't take ⏰ as a reaction).
- **Points.** 5, 10 or 15 for an easy, medium or hard question, and 5
  more for the first right answer (marked ⚡).
- **Ending early.** A question ends once everyone who joined has
  answered. The player who started the quiz can finish it with
  `/quiz end`.
- **No repeats.** The quiz avoids questions the chat had in the last 30
  days.
- **After the quiz,** for an hour, a reply to one of its messages gets
  "That quiz is over. Start another with /quiz."

## Quick start

You need signalbot at `c755fc7` or newer (`f6a3c5c` or newer for the
lobby's buttons), with a model set up, and
Go 1.27 or newer.

**The quick way**, with signalbot `29bba8b` or newer, on Linux amd64 or arm64:

```
sudo signalbot addon install quiz
```

That downloads the nightly build of `main`, checks it against the release's
`SHA256SUMS`, puts it in `/opt/signalbot-addons`, and writes the server
in step 2, enabled, to `/etc/signalbot/mcp.d/quiz.json`. Point
`MCP_CONFIG` at `/etc/signalbot/mcp.d` in signalbot's environment file
(`/etc/signalbot.env`), restart signalbot, and send `/quiz`.
`sudo signalbot addon disable quiz` turns it off, and `enable` on again; see
[Installing an addon](https://github.com/robdevops/signalbot/blob/main/docs/FILES_LINKS_TOOLS_MCP.md#installing-an-addon).

Or by hand:

1. **Build it:**

   ```
   git clone https://github.com/robdevops/TriviaQuiz.git
   cd TriviaQuiz
   CGO_ENABLED=0 go build -ldflags='-s -w' -o /tmp/quiz . && sudo install -D -m 755 /tmp/quiz /opt/signalbot-addons/quiz
   ```

   Or skip building: download the nightly build of `main` (untested; each
   one replaces the last at
   [releases/tag/nightly](https://github.com/robdevops/TriviaQuiz/releases/tag/nightly),
   Linux amd64 and arm64):

   ```
   curl -fsSLO https://github.com/robdevops/TriviaQuiz/releases/download/nightly/quiz-addon-linux-amd64.tar.gz
   curl -fsSLO https://github.com/robdevops/TriviaQuiz/releases/download/nightly/SHA256SUMS
   sha256sum -c --ignore-missing SHA256SUMS
   tar -xzf quiz-addon-linux-amd64.tar.gz && sudo install -D -m 755 quiz-addon-linux-amd64/quiz /opt/signalbot-addons/quiz
   ```

2. **Add it to the MCP servers file** (`MCP_CONFIG`). It must be called
   `quiz`. `chats: ["all"]` plays in every group; list group IDs to limit
   it, and add `"dms": true` to play in DMs too. The `model` permission
   is essential: the bot's model writes the questions. `react` lets the
   bot put the ✏️ (✍ on Telegram) on a counted answer and the ⏰ (😱 on
   Telegram) on a question with 5 seconds left.

   ```jsonc
   "quiz": {
     "command": "/opt/signalbot-addons/quiz",
     "chat_commands": {"quiz": {"tool": "quiz", "direct": true, "example": "/quiz 80s music", "timeout": "90s"}},
     "addon": {
       "chats": ["all"],
       "post": true, "watch": true, "react": true,
       "model": {"per_hour": 30, "max_tokens": 4000}
     }
   }
   ```

   With `MCP_CONFIG` a directory, such as `/etc/signalbot/mcp.d`, put it
   in a file of its own there, `quiz.json`, as `{"mcpServers": {…}}`.

3. **Restart signalbot** and type `/quiz` in the group.

Nothing else needs setting. All the settings (such as `QUIZ_DIFFICULTY`
and `QUIZ_LANGUAGE`), the permissions, and the Docker and systemd notes
are in [docs/DETAILS.md](docs/DETAILS.md#settings-in-full).

## Credits and privacy

The questions come from the bot's own model, through MCP sampling. The
topic and the quiz's prompt go to the model. The quiz marks answers
itself; a text answer it doesn't accept goes to the model at the reveal,
to be marked leniently (misspellings, other names for the same thing),
numbered and without names. It never logs names or message text.

More: [docs/DETAILS.md](docs/DETAILS.md)
