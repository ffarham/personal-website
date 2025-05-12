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

    const [isAtomHidden, setIsAtomHidden] = useState(false);

    useEffect(() => {
        if (searchEmb?.length > 0 && !areEmbeddingsSimilar(searchEmb, atom?.embedding)) {
            setIsAtomHidden(true);
            setHiddenAtomsArr(prevArr => {
                const newArr = [...prevArr];
                newArr[index] = true;
                return newArr;
            });
        } else {
            // edge cases:
            // - search embedding length is 0
            // - changes in embedding similarity
            setIsAtomHidden(false);
            setHiddenAtomsArr(prevArr => {
                const newArr = [...prevArr];
                newArr[index] = false;
                return newArr;
            });
        }
    }, [searchEmb]);

    return (
        <div hidden={isAtomHidden} className="flex flex-col gap-y-1">
            <p className="text-xs md:text-sm font-semibold">{ atom?.heading }</p>
            {atom?.paragraphs?.map((paragraph, index) => <MyParagraph key={index} {...paragraph} />)}
        </div>
    );
};

export default MyContentAtom;