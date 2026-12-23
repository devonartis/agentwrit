# Audit entries that cannot be saved: stories

The save failure is real: a second database client holds the write lock of the test broker's own database. The auditor reads the saved database and checks the chain with its own code.

- S1 [PRECONDITION] With saving healthy, health says ok with 0 unsaved entries and the saved log verifies.
- S2 [ACCEPTANCE] While saving fails, apps and agents keep working, and the operator sees it: health says degraded with the count, the metric shows it, the broker log says so.
- S3 [ACCEPTANCE] When saving works again, every held entry is written without any request being needed. The auditor finds every entry, in order, with an unbroken chain. Health says ok.
- S4 [ACCEPTANCE] After a normal restart new entries are saved and the chain stays unbroken.
- S5 [ACCEPTANCE] The broker is stopped while saving still fails: the log says how many entries are lost. The saved log has no hole.
- S6 [ACCEPTANCE] The broker is killed while saving still fails: the saved log has no hole, and after the restart new entries are saved.
