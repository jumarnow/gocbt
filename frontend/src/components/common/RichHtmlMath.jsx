import { useMemo } from 'react';
import katex from 'katex';

function renderMathInHtml(rawHtml) {
  if (!rawHtml) return '';

  // Block math $$...$$
  let processed = rawHtml.replace(/\$\$([\s\S]+?)\$\$/g, (_, tex) => {
    try {
      return katex.renderToString(tex.trim(), { displayMode: true, throwOnError: false });
    } catch {
      return tex;
    }
  });

  // Inline math $...$ (avoid matching prices or HTML tags)
  processed = processed.replace(/(?<!\\)\$([^$\n<>]+?)\$/g, (_, tex) => {
    try {
      return katex.renderToString(tex.trim(), { displayMode: false, throwOnError: false });
    } catch {
      return tex;
    }
  });

  return processed;
}

export default function RichHtmlMath({ html = '', className = '' }) {
  const rendered = useMemo(() => renderMathInHtml(html), [html]);

  return (
    <div
      className={`prose prose-sm max-w-none [&_img]:max-h-72 [&_img]:rounded-lg [&_img]:my-2 ${className}`}
      dangerouslySetInnerHTML={{ __html: rendered }}
    />
  );
}
