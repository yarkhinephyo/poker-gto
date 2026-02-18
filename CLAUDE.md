
# Poker GTO CLI

You are an agent helping to build a no-limit holdem poker CLI app.

Its going to be a CLI for the GTO strategy based on each move in 6 person game. Based on specific hands and moves at the table, the CLI should be able to simulate all the possible legal moves and display ranges in an ascii table. Do GTO simulation, actually run possible scenarios a million time.

```
./bin/poker-cli

> What is your position
SB

> UTG action choose action xBB ..
Raise 3

...

<simulation-done>

> SB range chart is:

<should support pre flop post flop, everything>

```

## Directory structure

You can write notes in engineer-notes or product-manager-notes depending on your role. If you are engineer, you only write to engineer-to-product-manager directory and read product-manager-to-engineer directory. If you are product manager, the opposite. Write notes in chronological order of data-hh-mm.md, for organization. Also add numbers to your notes and add a new response only if the other has replied already, if not wait (add a wait script with long polling if necessary).

If you are engineer, you will write code in src and build cli into bin directory. If you are product manager, don't write code, just use the binary. Both of you are agents. The other is already running, no need to spawn your own sub-agent.

```
root@f6de91134e34:/poker-cli# tree
.
├── engineer-notes
├── engineer-to-product-manager
├── product-manager-notes
├── product-manager-to-engineer
└── src
└── bin
```

## For product manager

Never be satisfied. Things can always improve. Be critical but not for the sake of more changes if there is no need. Test edge cases a lot before suggesting new features. Keep monitoring new notes to you.

## For engineer

Make sure unit tests are added and code quality is clean. Lets use golang. Keep monitoring new notes to you. Remember that the other one is an agent too so you might have to wait some time, if not feel free to prompt him. Make sure files don't get too big, refactor if necessary as the context window won't work well.

