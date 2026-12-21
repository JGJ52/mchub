# mchub

[![License: MIT](https://img.shields.io/badge/License-MIT-red.svg)](https://mit-license.org)
![Works On: My Machine](https://img.shields.io/badge/works_on-my_machine-red)
![Time](https://hackatime.hackclub.com/api/v1/badge/U0922GMGGTU/JGJ52/mchub?color=red)

## Mirrors
[![Forgejo](https://img.shields.io/badge/Forgejo-git.jgj52.dev-f54927)](https://git.jgj52.dev/JGJ52/mchub)
[![GitHub](https://img.shields.io/badge/GitHub-github.com-181717)](https://github.com/JGJ52/mchub)

## What it is
mchub is a lightweight tcp server for minecraft\
which checks what address the client is joining to\
and decides based on that to what backend server to forward traffic to

no, its not like velocity, it does nothing more than routing player to different servers based on address

## How to run it
1. Download the right binary from the [releases page](https://git.jgj52.dev/JGJ52/mchub/releases)
2. Download the [example config](https://git.jgj52.dev/JGJ52/mchub/src/branch/master/config.yml) to config.yml
3. Configure it for yourself
4. Make it executable with ``chmod +x``
5. Run it