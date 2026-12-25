# language: en
# @anchors
#   code: STFTF
#   ref: GRPRG
#   updated_at: 2026-12-25
#   layer: feature

@GRPRG
Feature: GraphPersistence — saving and loading the map file without churn and without partial reads

  @GRPRG-B01 @unit-level
  Scenario: Saving stamps the current format and the running binary's release
    Given a graph that carries no format number, and a running binary whose release is 0.1.10
    When the graph is saved
    Then the file says version 4 and generated_by 0.1.10, and it loads back with no migration asked

  @GRPRG-B02 @unit-level
  Scenario: The saved file starts with the fixed comment header
    Given any graph
    When the graph is saved
    Then the first line of the file is the comment naming anchors.graph.yaml and anchors map build

  @GRPRG-B03 @unit-level
  Scenario: A save that changes only the writer's release leaves the file untouched
    Given a map saved by release 0.1.10
    When the same graph is saved by release dev
    Then the file on disk is byte for byte the same

  @GRPRG-B04 @unit-level
  Scenario: A real change rewrites the file with the running release
    Given a map saved by release 0.1.10 and then re-saved unchanged by release dev
    When a node is added and the graph is saved by release dev
    Then the file is rewritten and says generated_by dev

  @GRPRG-B08 @unit-level
  Scenario: A later release restamps an unchanged map, an earlier one does not
    Given a map saved by release 0.1.248
    When the same graph is saved by release 0.1.258, then by 0.1.250 and by dev
    Then the file says generated_by 0.1.258 and keeps it

  @GRPRG-B05 @unit-level
  Scenario: Loading a map in an unreadable format is refused
    Given a map file in format 1 and another in format 9
    When each is loaded
    Then each load returns the format refusal and no graph

  @GRPRG-I01 @unit-level
  Scenario: A saved graph loads back unchanged
    Given a graph with nodes, an edge with a stamp and a judgment, and a node signal
    When the graph is saved and loaded back
    Then the loaded graph equals the saved one

  @GRPRG-X01 @unit-level
  Scenario: An unreadable map yields no graph at all
    Given a map file in format 9 that also holds nodes
    When it is loaded
    Then no graph is returned, not even the nodes it recognised

  @GRPRG-E01 @unit-level
  Scenario: Loading a missing file returns the read error
    Given a path where no file exists
    When it is loaded
    Then an error is returned and no graph

  @GRPRG-E02 @unit-level
  Scenario: Loading text that is not the map returns the parse error
    Given a file whose text is not the map's structure
    When it is loaded
    Then an error is returned and no graph

  @GRPRG-E04 @unit-level
  Scenario: Saving into a missing directory returns the write error
    Given a path inside a directory that does not exist
    When a graph is saved there
    Then the write error is returned

  @GRPRG-B06 @unit-level
  Scenario: A map read from bytes is read like one from disk
    Given the bytes of a current map and of a map in an unreadable format
    When each is read from its bytes
    Then the first gives its graph and the second the format refusal naming where it came from

  @GRPRG-B07 @unit-level
  Scenario: An empty signal loads as no signal
    Given a map with a node whose signal is empty and one whose signal was measured
    When it is loaded
    Then the first has no signal and the second keeps its own

  @GRPRG-B09 @unit-level
  Scenario: The map is written a node and an edge at a time, in the very bytes the whole graph marshals to
    Given graphs with nodes, edges, judgments and flow, with no lists, with nodes only, and with no metadata
    When each is marshalled an item at a time and as a whole
    Then the bytes are the same

  @GRPRG-B10 @unit-level
  Scenario: The evidence is written to the signals file, a line per measured node, and the map holds none
    Given a map of three nodes, two of them measured, one with proofs set aside
    When it is saved
    Then the map holds no evidence, and the signals file has a line for each measured node in the map's order

  @GRPRG-B11 @unit-level
  Scenario: The edges' ends and the files a closure read are named by key, and read back as paths
    Given an edge between two nodes, an edge to a file outside the map, and a closure reading a node and an outside file
    When the map is saved and loaded
    Then the nodes are named by key and the outside files by path, and the graph read back is the one saved

  @GRPRG-B12 @unit-level
  Scenario: Two paths with one key, or an edge's end that is another node's key, are refused naming both
    Given two paths made to share a key, and an edge whose end is a node's key
    When each map is saved
    Then each is refused, naming the paths and the key

  @GRPRG-B13 @unit-level
  Scenario: Merging the signals file keeps each node's side that ingested last, ours on a tie, with both sides' proofs set aside
    Given a node only ours measured, nodes both measured at different times, and a node only theirs measured
    When the two sides are merged
    Then each node keeps the side that ingested last, the proofs set aside of both, ours first and theirs after; an unreadable side is refused

  @GRPRG-B14 @unit-level
  Scenario: A map that still holds its evidence and its edges by path is read whole, and the next save moves the evidence out
    Given a map with a signal inline and an edge by path
    When it is loaded and saved
    Then the signal and the edge are read, and the signals file holds the signal

  @GRPRG-B15 @unit-level
  Scenario: The map alone is read and written with no signals file, for the merge driver's temporary sides
    Given a map with evidence
    When it is written and read as the map alone, at a temporary path
    Then nothing is written beside it, and it reads back with its keys resolved and no evidence

  @GRPRG-B16 @unit-level
  Scenario: A rebuild refuses a map in a format it does not read
    Given no map, a map with merge markers, a map in format 8, and a map in the current format
    When the map a rebuild starts from is read
    Then none, none, the format error naming anchors migrate, and the map

  @GRPRG-B17 @unit-level
  Scenario: The deltas are laid over the base in the order of their names
    Given a base and two deltas, one replacing a node, removing another and adding a third
    When they are laid over the base
    Then the later delta's line wins, the removed node is gone and the new one follows the base's

  @GRPRG-B18 @unit-level
  Scenario: A save writes the base for a project with none, and a delta of what changed otherwise
    Given a project with no signals, then one with a base
    When signals are saved, the same lines reordered, then changed, then changed again
    Then the first writes the base, the reorder writes nothing, the change writes a delta of only what changed, and the next change rewrites that delta while it is uncommitted

  @GRPRG-B19 @unit-level
  Scenario: Compacting folds the deltas into the base and removes them
    Given a base and a delta removing one of its nodes
    When the signals are compacted twice
    Then the base loses that node, the folder goes, and the second time folds nothing

  @GRPRG-B20 @unit-level
  Scenario: The base and every delta are the map's signals
    Given the base file, a delta, a lookalike name and the map
    When each is asked whether it is the map's signals
    Then the base and the delta are, the others not

  @GRPRG-B21 @unit-level
  Scenario: A save keeps only what the evidence changed
    Given held signals, and new ones where one node changed only its time of ingestion and a time within twice, one a time beyond twice, one its evidence, one a time below half, one a capture test, and one is new
    When the new signals are settled over the held ones
    Then the first keeps the held line, the times beyond the drift, the changed evidence and the capture test keep the new line and time, and a save that only ingested again writes nothing

  @GRPRG-B22 @unit-level
  Scenario: A read map is kept in the machine state, and read from there while its sources stay as they were
    Given a saved map with signals
    When it is read twice, with the cache off and on, then a delta arrives, then the cache is broken
    Then the kept read is the fresh read; the delta is read; the broken cache reads the map again
