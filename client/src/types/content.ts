export type Text = {
    text: string
    link: string
};

export type Paragraph = {
    content: Text[] 
}

export type ContentAtom = {
    heading: Text
    paragraphs: Paragraph[]
};

export type ContentMolecule = {
    heading: Text
    subheading: Text
    atoms: ContentAtom[]
};

export type ContentCompound = {
    heading: Text
    subheading: Text
    molecules: ContentMolecule[]
};


