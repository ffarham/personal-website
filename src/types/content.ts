export type HyperLink = {
    text: string
    link: string
};

export type Paragraph = {
    context: String
    content: (string | HyperLink)[] 
    embedding: number[]
}

export type ContentAtom = {
    heading: string
    context: string
    paragraphs: Paragraph[]
};

export type ContentMolecule = {
    heading: string
    subheading: string
    context: string
    atoms: ContentAtom[]
};

export type ContentCompound = {
    bgColour: string
    heading: string
    subheading: string | HyperLink
    molecules: ContentMolecule[]
};
