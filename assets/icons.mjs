// Optional artwork rebuild. Run from the project root with Node and Inkscape.
import {execFileSync} from 'node:child_process'
import {readFileSync, writeFileSync} from 'node:fs'

const base = readFileSync('assets/orbit.svg','utf8')
const marks = {
  orbit: '',
  active: '<path d="M18 36 Q33 34 39 24 A5 5 0 1 1 43 32 Q32 42 18 36" fill="#00e8d0" stroke="#050d26" stroke-width="2"/>',
  paused: '<path d="M21 20h8v24h-8z M35 20h8v24h-8z" fill="#050d26" stroke="#fafafa" stroke-width="1.5"/>',
  unavailable: '<path d="M28 18h8l-1 17h-6z M28 39h8v8h-8z" fill="#ffab40" stroke="#050d26" stroke-width="2"/>',
}

// ICO entries point to full PNG images, including transparency.
for (const [name,mark] of Object.entries(marks)) {
  const sizes = [16,20,24,32,48,64]
  if (name === 'orbit') sizes.push(128,256)
  const header = Buffer.alloc(6 + sizes.length * 16)
  header.writeUInt16LE(1,2)
  header.writeUInt16LE(sizes.length,4)
  let offset = header.length
  const frames = sizes.map((size,i) => {
    let input = base.replace('</svg>',mark+'</svg>')
    if (size <= 24) input = input.replace('1.8"', '2.7"').replace('55 17','56 19').replace('M39 3','M37 3')
    const png = execFileSync('inkscape',['--pipe','--export-type=png','--export-width='+size,'--export-filename=-'],{input})
    const p = 6 + i * 16
    header[p] = header[p+1] = size % 256
    header.writeUInt16LE(1,p+4)
    header.writeUInt16LE(32,p+6)
    header.writeUInt32LE(png.length,p+8)
    header.writeUInt32LE(offset,p+12)
    offset += png.length
    return png
  })
  writeFileSync('assets/'+name+'.ico',Buffer.concat([header,...frames]))
}
