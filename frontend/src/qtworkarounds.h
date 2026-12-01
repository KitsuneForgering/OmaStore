#pragma once

#include <QProcessEnvironment>
#include <QString>

// Workarounds for bugs in the Qt the system provides.
namespace QtWorkarounds {
// Qt 6.12.0 segfaults in QSGBatchRenderer::prepareAlphaBatches() when a Text
// with many glyph nodes (long Markdown, tables, code spans) is laid out again,
// as when a tiled window is resized: the node became a "batch root" and the
// recycled glyph nodes never get a matrix back (QTBUG-151670, fixed in 6.12.1;
// issue #25). On that version only, the renderer's thresholds are raised so
// that no node becomes a batch root. Variables the user set are left alone.
// Call before the first window is created.
void apply(const QString &qtVersion = QString::fromLatin1(qVersion()));

// The system environment without what apply() added, for programs started on
// the user's behalf.
QProcessEnvironment childEnvironment();
} // namespace QtWorkarounds
