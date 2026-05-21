#!/bin/bash
multipass launch 24.04 \
  --name devstack \
  --cpus 4 \
  --memory 10G \
  --disk 40G