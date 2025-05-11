export type HyperLink = {
    text: string
    link: string
};

export type Paragraph = {
    content: (string | HyperLink)[] 
}

export type ContentAtom = {
    heading: string
    paragraphs: Paragraph[]
    context: string
    embedding: number[]
};

export type ContentMolecule = {
    heading: string
    subheading: string
    atoms: ContentAtom[]
};

export type ContentCompound = {
    bgColour: string
    heading: string
    subheading: string | HyperLink
    molecules: ContentMolecule[]
};
