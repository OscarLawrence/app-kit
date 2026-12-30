# What four versions of one app show

Date: 2026-12-30. The dart counter now exists with every kit, in one repository. The details are in
`kits/<kit>/docs/FEEDBACK-dart-counter.md` for [Qt](../kits/qt/docs/FEEDBACK-dart-counter.md),
[GPUI](../kits/gpui/docs/FEEDBACK-dart-counter.md) and [Blood](../kits/blood/docs/FEEDBACK-dart-counter.md).

1. **The same parts were missing each time.** Storage that keeps damaged data, a versioned backup, a confirm dialog, a
   labelled field, a notice for a failed save, and two languages. The web kit is the furthest. The contract could list
   them as what every starter shows.
2. **A failed save needs one rule.** All versions use the same: change a copy, store it, then show it. It is short, easy
   to test, and could be in the contract.
3. **Shared expected results are worth it.** The web app writes example matches with their results, and the Qt and GPUI
   tests compare themselves. This caught a Qt reader that refused every saved match. The contract could describe the
   pattern for apps with more than one version.
4. **Pictures find what tests don't.** In both native apps, long German words broke the layout while all tests passed.
   Each kit should be able to draw every page, narrow, in the longest language.
5. **Several apps in one repository.** Generated workflows and packages expect to be at the root.
