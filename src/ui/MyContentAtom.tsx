import React, { useState, Dispatch, SetStateAction, useEffect } from "react";
import { ContentAtom } from "../types/content";
import MyParagraph from "./MyParagraph";
import { areEmbeddingsSimilar } from "../services/EmbeddingService";

interface MyContentAtomProps {
    index: number;
    atom: ContentAtom;
    searchEmb: number[];
    setHiddenAtomsArr: Dispatch<SetStateAction<boolean[]>>;
};

function MyContentAtom( props: MyContentAtomProps) {
    const { index, atom, searchEmb, setHiddenAtomsArr } = props;

    let initialHiddenParagraphsArr: boolean[] = []
    for (let i = 0; i < atom?.paragraphs.length; i++) {
        initialHiddenParagraphsArr.push(false);
    }

    const [isAtomHidden, setIsAtomHidden] = useState(false);
    const [hiddenParagraphsArr, setHiddenParagraphsArr] = useState(initialHiddenParagraphsArr);

     useEffect(() => {
        const shouldHideAtom = hiddenParagraphsArr.every(value => value === true);
        setIsAtomHidden(shouldHideAtom);
        setHiddenAtomsArr(prevArr => {
            const newArr = [...prevArr];
            newArr[index] = shouldHideAtom;
            return newArr;
        });
    }, [hiddenParagraphsArr]);

    return (
        <div hidden={isAtomHidden} className="flex flex-col gap-y-1">
            <p className="text-xs md:text-sm font-semibold">{ atom?.heading }</p>
            {atom?.paragraphs?.map((paragraph, index) => <MyParagraph key={index} {...{index, paragraph, searchEmb, setHiddenParagraphsArr}} />)}
        </div>
    );
};

export default MyContentAtom;