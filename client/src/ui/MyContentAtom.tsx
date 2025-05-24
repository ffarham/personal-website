import { ContentAtom } from "../types/content";
import MyParagraph from "./MyParagraph";

interface MyContentAtomProps {
    index: number;
    atom: ContentAtom;
};

function MyContentAtom( props: MyContentAtomProps) {
    const { index, atom } = props;

    let initialHiddenParagraphsArr: boolean[] = []
    for (let i = 0; i < atom.paragraphs.length; i++) {
        initialHiddenParagraphsArr.push(false);
    }

    return (
        <div className="flex flex-col gap-y-1">
            <p className="text-xs md:text-sm font-semibold">{ atom.heading.text }</p>
            {atom.paragraphs.map((paragraph, index) => <MyParagraph key={index} {...{index, paragraph}} />)}
        </div>
    );
};

export default MyContentAtom;