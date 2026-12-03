---
title: Commands and synchronization
weight: 3
---

A command buffer records one sequence of GPU work. Begin it, record commands,
submit or present it once, and then discard it.

## Rendering

`BeginRenderPass` receives the current color and optional depth attachments.
There are no persistent render-pass objects. A typical pass:

1. Begins with its attachment set.
2. Binds a graphics pipeline.
3. Sets viewport and scissor state.
4. Records draws.
5. Ends the pass.

Attachment load operations decide whether prior contents are kept, cleared, or
ignored. Store operations decide whether pass results survive afterward.

## Drawing

GameKit supports direct, indexed, and indexed-indirect drawing. Every draw
contains its own root data so it cannot accidentally inherit the previous
draw's parameters.

Indirect drawing lets compute-generated argument buffers drive geometry without
a CPU readback.

## Compute and copies

Compute dispatches can be direct or indirect. Copy commands move data between
buffers and textures for upload, readback, screenshots, and GPU-only resource
initialization.

## Barriers

Recording order alone does not make the output of one command visible to a
later consumer. Insert a barrier between the producing stage and consuming
stage.

Common patterns include:

- Transfer to vertex or compute after uploading a buffer.
- Compute to indirect after generating draw arguments.
- Compute to fragment after writing a sampled texture.
- Color output to fragment after rendering into a texture.

Barriers use pipeline stages rather than resource lists. The application must
still know which work produces and consumes each resource.

## Fences

Submission returns a fence representing completion. Wait for it before
recycling per-frame storage or destroying resources used by that submission.
Use several frame contexts when the CPU should prepare a later frame while the
GPU executes an earlier one.

## Timestamp queries

Timestamp pools measure GPU execution. Reset the relevant slots, write
timestamps at useful pipeline stages, wait for completion, and convert the tick
difference using `TimestampPeriod`.
